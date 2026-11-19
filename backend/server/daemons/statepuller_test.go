package daemons

import (
	"net"
	"sort"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	keactrl "isc.org/stork/daemonctrl/kea"
	"isc.org/stork/datamodel/daemonname"
	"isc.org/stork/datamodel/protocoltype"
	"isc.org/stork/server/agentcomm"
	agentcommtest "isc.org/stork/server/agentcomm/test"
	"isc.org/stork/server/configreview"
	kea "isc.org/stork/server/daemons/kea"
	daemonstest "isc.org/stork/server/daemons/test"
	dbmodel "isc.org/stork/server/database/model"
	dbmodeltest "isc.org/stork/server/database/model/test"
	dbtest "isc.org/stork/server/database/test"
	"isc.org/stork/server/dnsop"
	storktest "isc.org/stork/server/test/dbmodel"
)

//go:generate mockgen -package=daemons -destination=dispatchermock_test.go isc.org/stork/server/configreview Dispatcher
//go:generate mockgen -package=daemons -destination=connectedagentsmock_test.go isc.org/stork/server/agentcomm ConnectedAgents
//go:generate mockgen -package=daemons -destination=dnsmanagermock_test.go isc.org/stork/server/dnsop Manager

// Check creating and shutting down StatePuller.
func TestStatsPullerBasic(t *testing.T) {
	// prepare db
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// set one setting that is needed by puller
	setting := dbmodel.Setting{
		Name:    "state_puller_interval",
		ValType: dbmodel.SettingValTypeInt,
		Value:   "60",
	}
	_, err := db.Model(&setting).Insert()
	require.NoError(t, err)

	// Fake agents, event center and config review dispatcher.
	fa := agentcommtest.NewFakeAgents(nil, nil)
	fec := &storktest.FakeEventCenter{}
	fd := &storktest.FakeDispatcher{}

	sp, err := NewStatePuller(StatePullerState{
		DB:                         db,
		Agents:                     fa,
		EventCenter:                fec,
		ReviewDispatcher:           fd,
		DHCPOptionDefinitionLookup: dbmodel.NewDHCPOptionDefinitionLookup(),
		DNSManager:                 nil,
	})
	require.NoError(t, err)
	require.NotNil(t, sp.PeriodicPuller)

	sp.Shutdown()
}

// Creates Kea mock returning an error response for old access point and a
// successful response for new access point.
// It is aware of the order of calls.
func createKeaMockForAccessPointChange(t *testing.T) func(int, agentcomm.ControlledDaemon, []any) {
	return func(i int, daemon agentcomm.ControlledDaemon, responses []any) {
		accessPoint, err := daemon.GetAccessPoint(dbmodel.AccessPointControl)
		require.NoError(t, err)

		switch {
		case daemon.GetName() == daemonname.DHCPv4 && accessPoint.Address == "203.0.113.111":
			// The DHCPv4 daemon with an old access point is offline, so the
			// puller should not be able to retrieve its state.
			versionResponse := responses[0].(*kea.VersionGetResponse)
			versionResponse.Result = keactrl.ResponseError
			versionResponse.Text = "server is likely to be offline"

			response := responses[1].(*keactrl.Response)
			response.Result = keactrl.ResponseError
			response.Text = "server is likely to be offline"

			statusResponse := responses[2].(*kea.StatusGetResponse)
			statusResponse.Result = keactrl.ResponseError
			statusResponse.Text = "server is likely to be offline"
		case daemon.GetName() == daemonname.DHCPv4 && accessPoint.Address == "203.0.113.123":
			// The DHCPv4 daemon with a new access point is online, so the
			// puller should be able to retrieve its state.
			r := responses[1].(*keactrl.Response)
			r.Arguments = []byte(`{ "Dhcp4": {} }`)
		case daemon.GetName() == daemonname.CA:
			// The CA daemon is online, so the puller should be able to
			// retrieve its state.
			r := responses[1].(*keactrl.Response)
			r.Arguments = []byte(`{ "Control-agent": {} }`)
		default:
			require.FailNow(t, "unexpected call to fake agents")
		}
	}
}

// Check if puller correctly pulls data.
func TestStatePullerPullData(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// prepare fake agents
	fa := agentcommtest.NewFakeAgents(createKeaMockForAccessPointChange(t), nil)
	fa.MachineState = &agentcomm.State{
		AgentVersion: "2.4.0",
		Daemons: []*agentcomm.Daemon{
			{
				Name: daemonname.DHCPv4,
				// access point is changing from 203.0.113.111 to 203.0.113.123
				AccessPoints: []dbmodel.AccessPoint{{
					Type:    dbmodel.AccessPointControl,
					Address: "203.0.113.123",
					Port:    1234,
				}},
			},
			{
				Name: daemonname.Bind9,
				AccessPoints: []dbmodel.AccessPoint{
					{
						Type:    dbmodel.AccessPointControl,
						Address: "203.0.113.123",
						Port:    124,
						Key:     "abcd",
					},
					{
						Type:    dbmodel.AccessPointStatistics,
						Address: "203.0.113.123",
						Port:    5678,
					},
				},
			},
			{
				Name: daemonname.PDNS,
				AccessPoints: []dbmodel.AccessPoint{{
					Type:    dbmodel.AccessPointControl,
					Address: "203.0.113.123",
					Port:    134,
					Key:     "abcd",
				}},
			},
			{
				Name: daemonname.CA,
				AccessPoints: []dbmodel.AccessPoint{{
					Type:    dbmodel.AccessPointControl,
					Address: "203.0.113.111",
					Port:    5678,
				}},
			},
		},
		Interfaces: []agentcomm.NetworkInterface{{
			Name:            "eth0",
			Flags:           uint32(net.FlagUp),
			HardwareAddress: []byte{1, 2, 3, 4, 5, 6},
			IPAddresses:     []string{"1.1.1.1", "2.2.2.2"},
		}},
	}

	// prepare fake event center
	fec := &storktest.FakeEventCenter{}

	// Ensure that the puller initiated configuration review for the Kea daemons.
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	fd := NewMockDispatcher(ctrl)

	fd.EXPECT().BeginReview(gomock.Cond(func(daemon *dbmodel.Daemon) bool {
		return daemon.Name == daemonname.CA
	}), gomock.Any(), gomock.Any())
	fd.EXPECT().BeginReview(gomock.Cond(func(daemon *dbmodel.Daemon) bool {
		return daemon.Name == daemonname.DHCPv4 && daemon.AccessPoints[0].Address == "203.0.113.111"
	}), gomock.Any(), gomock.Any())
	fd.EXPECT().BeginReview(gomock.Cond(func(daemon *dbmodel.Daemon) bool {
		return daemon.Name == daemonname.DHCPv4 && daemon.AccessPoints[0].Address == "203.0.113.123"
	}), gomock.Any(), gomock.Any())

	// add one machine with one kea daemon
	m := &dbmodel.Machine{
		ID:         0,
		Address:    "localhost",
		AgentPort:  8080,
		Authorized: true,
	}
	err := dbmodel.AddMachine(db, m)
	require.NoError(t, err)
	require.NotEqual(t, 0, m.ID)

	d := dbmodel.NewDaemon(m, daemonname.DHCPv4, true, []*dbmodel.AccessPoint{{
		Type:    dbmodel.AccessPointControl,
		Address: "203.0.113.111",
		Port:    1234,
		Key:     "",
	}})
	err = d.SetKeaConfigFromJSON([]byte(`{"Dhcp4": { }}`))
	require.NoError(t, err)
	err = dbmodel.AddDaemon(db, d)
	require.NoError(t, err)
	require.NotEqual(t, 0, d.ID)

	// set one setting that is needed by puller
	setting := dbmodel.Setting{
		Name:    "state_puller_interval",
		ValType: dbmodel.SettingValTypeInt,
		Value:   "60",
	}
	_, err = db.Model(&setting).Insert()
	require.NoError(t, err)

	// Make sure that the zone transfer tracking is started for the BIND 9 daemon.
	dm := NewMockManager(ctrl)
	dm.EXPECT().PopulateMachineIPAddressCache().Return(nil)
	dm.EXPECT().StartXFRTrackingForDaemon(gomock.Cond(func(daemon *dbmodel.Daemon) bool {
		return daemon.Name == daemonname.Bind9
	})).Return(nil)

	// prepare stats puller
	sp, err := NewStatePuller(StatePullerState{
		DB:                         db,
		Agents:                     fa,
		EventCenter:                fec,
		ReviewDispatcher:           fd,
		DHCPOptionDefinitionLookup: dbmodel.NewDHCPOptionDefinitionLookup(),
		DNSManager:                 dm,
	})
	require.NoError(t, err)
	// shutdown state puller at the end
	defer sp.Shutdown()

	// invoke pulling state
	err = sp.pullData()
	require.NoError(t, err)

	// check if daemons have been updated correctly
	daemons, err := dbmodel.GetAllDaemons(db)
	require.NoError(t, err)
	require.Len(t, daemons, 5)

	var keaDaemons []*dbmodel.Daemon
	for _, daemon := range daemons {
		if daemon.Name == daemonname.DHCPv4 {
			keaDaemons = append(keaDaemons, &daemon)
		}
	}
	sort.Slice(keaDaemons, func(i, j int) bool {
		return keaDaemons[i].ID < keaDaemons[j].ID
	})

	require.Len(t, keaDaemons, 2)
	// The daemon with access point before change. It's no longer active but
	// should still be in the database.
	require.Len(t, keaDaemons[0].AccessPoints, 1)
	require.EqualValues(t, keaDaemons[0].AccessPoints[0].Address, "203.0.113.111")
	require.False(t, keaDaemons[0].Active)
	// The daemon with updated access point.
	require.Len(t, keaDaemons[1].AccessPoints, 1)
	require.EqualValues(t, keaDaemons[1].AccessPoints[0].Address, "203.0.113.123")
	require.True(t, keaDaemons[1].Active)

	// Make sure that the IP addresses are present in the database.
	addrs, err := dbmodel.GetMachineNetworkInterfaceIPAddresses(db, dbmodel.MachineNetworkInterfaceIPAddressRelationInterface)
	require.NoError(t, err)
	require.Len(t, addrs, 2)
	require.NotNil(t, addrs[0].Interface)
	require.Equal(t, "eth0", addrs[0].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[0].Interface.Flags)
	require.Contains(t, addrs[0].IPAddress, "1.1.1.1")
	require.Contains(t, addrs[1].IPAddress, "2.2.2.2")
}

// Test that the network interfaces are correctly updated in the database when the
// agent returns different lists of network interfaces.
func TestStatePullerPullDataNetworkInterfacesOverride(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Mock responses from the agents. First two calls return the same list of IP addresses,
	// the third call returns a different list of IP addresses.
	mock := NewMockConnectedAgents(ctrl)
	mock.EXPECT().GetState(gomock.Any(), gomock.Any()).Return(&agentcomm.State{
		AgentVersion: "2.4.0",
		Interfaces: []agentcomm.NetworkInterface{
			{
				Name:            "eth0",
				Flags:           uint32(net.FlagUp),
				HardwareAddress: []byte{1, 2, 3, 4, 5, 6},
				IPAddresses:     []string{"1.1.1.1", "3.3.3.3"},
			},
			{
				Name:            "eth1",
				Flags:           uint32(net.FlagUp),
				HardwareAddress: []byte{7, 8, 9, 10, 11, 12},
				IPAddresses:     []string{"2.2.2.2", "4.4.4.4"},
			},
		},
	}, nil)
	mock.EXPECT().GetState(gomock.Any(), gomock.Any()).Return(&agentcomm.State{
		AgentVersion: "2.4.0",
		Interfaces: []agentcomm.NetworkInterface{
			{
				Name:            "eth1",
				Flags:           uint32(net.FlagUp),
				HardwareAddress: []byte{7, 8, 9, 10, 11, 12},
				IPAddresses:     []string{"4.4.4.4", "2.2.2.2"},
			},
			{
				Name:            "eth0",
				Flags:           uint32(net.FlagUp),
				HardwareAddress: []byte{1, 2, 3, 4, 5, 6},
				IPAddresses:     []string{"1.1.1.1", "3.3.3.3"},
			},
		},
	}, nil)
	mock.EXPECT().GetState(gomock.Any(), gomock.Any()).Return(&agentcomm.State{
		AgentVersion: "2.4.0",
		Interfaces: []agentcomm.NetworkInterface{
			{
				Name:            "eth0",
				Flags:           uint32(net.FlagUp),
				HardwareAddress: []byte{1, 2, 3, 4, 5, 6},
				IPAddresses:     []string{"1.1.1.1", "3.3.3.3"},
			},
			{
				Name:            "eth1",
				Flags:           uint32(net.FlagUp),
				HardwareAddress: []byte{7, 8, 9, 10, 11, 12},
				IPAddresses:     []string{"2.2.2.2", "4.4.4.4"},
			},
			{
				Name:            "eth2",
				Flags:           uint32(net.FlagUp),
				HardwareAddress: []byte{13, 14, 15, 16, 17, 18},
				IPAddresses:     []string{"5.5.5.5"},
			},
		},
	}, nil)

	// Add a machine.
	m := &dbmodel.Machine{
		ID:         0,
		Address:    "localhost",
		AgentPort:  8080,
		Authorized: true,
	}
	err := dbmodel.AddMachine(db, m)
	require.NoError(t, err)
	require.NotEqual(t, 0, m.ID)

	// This setting is required by the puller.
	setting := dbmodel.Setting{
		Name:    "state_puller_interval",
		ValType: dbmodel.SettingValTypeInt,
		Value:   "60",
	}
	_, err = db.Model(&setting).Insert()
	require.NoError(t, err)

	dm, err := dnsop.NewManager(daemonstest.ManagerAccessorsWrapper{
		DB:     db,
		Agents: mock,
	})
	require.NoError(t, err)

	sp, err := NewStatePuller(StatePullerState{
		DB:                         db,
		Agents:                     mock,
		EventCenter:                &storktest.FakeEventCenter{},
		ReviewDispatcher:           nil,
		DHCPOptionDefinitionLookup: dbmodel.NewDHCPOptionDefinitionLookup(),
		DNSManager:                 dm,
	})
	require.NoError(t, err)
	defer sp.Shutdown()

	// Trigger the puller to fetch and update the IP addresses.
	err = sp.pullData()
	require.NoError(t, err)

	// Make sure that the addrs are present in the database.
	addrs, err := dbmodel.GetMachineNetworkInterfaceIPAddresses(db, dbmodel.MachineNetworkInterfaceIPAddressRelationInterface)
	require.NoError(t, err)
	require.Len(t, addrs, 4)

	require.NotNil(t, addrs[0].Interface)
	require.Equal(t, "eth0", addrs[0].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[0].Interface.Flags)
	require.Contains(t, addrs[0].IPAddress, "1.1.1.1")

	require.NotNil(t, addrs[1].Interface)
	require.Equal(t, "eth1", addrs[1].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[1].Interface.Flags)
	require.Contains(t, addrs[1].IPAddress, "2.2.2.2")

	require.NotNil(t, addrs[2].Interface)
	require.Equal(t, "eth0", addrs[2].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[2].Interface.Flags)
	require.Contains(t, addrs[2].IPAddress, "3.3.3.3")

	require.NotNil(t, addrs[3].Interface)
	require.Equal(t, "eth1", addrs[3].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[3].Interface.Flags)
	require.Contains(t, addrs[3].IPAddress, "4.4.4.4")

	// Make sure that the IP addresses hash is present in the database.
	machine, err := dbmodel.GetMachineByID(db, m.ID)
	require.NoError(t, err)
	require.NotNil(t, machine)
	hash1 := machine.State.HostNetworkInterfacesHash
	require.NotEmpty(t, hash1)

	err = sp.pullData()
	require.NoError(t, err)

	// The interfaces should not change.
	addrs, err = dbmodel.GetMachineNetworkInterfaceIPAddresses(db, dbmodel.MachineNetworkInterfaceIPAddressRelationInterface)
	require.NoError(t, err)
	require.Len(t, addrs, 4)

	require.NotNil(t, addrs[0].Interface)
	require.Equal(t, "eth0", addrs[0].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[0].Interface.Flags)
	require.Contains(t, addrs[0].IPAddress, "1.1.1.1")

	require.NotNil(t, addrs[1].Interface)
	require.Equal(t, "eth1", addrs[1].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[1].Interface.Flags)
	require.Contains(t, addrs[1].IPAddress, "2.2.2.2")

	require.NotNil(t, addrs[2].Interface)
	require.Equal(t, "eth0", addrs[2].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[2].Interface.Flags)
	require.Contains(t, addrs[2].IPAddress, "3.3.3.3")

	require.NotNil(t, addrs[3].Interface)
	require.Equal(t, "eth1", addrs[3].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[3].Interface.Flags)
	require.Contains(t, addrs[3].IPAddress, "4.4.4.4")

	// The hash should not change.
	machine, err = dbmodel.GetMachineByID(db, m.ID)
	require.NoError(t, err)
	require.NotNil(t, machine)
	hash2 := machine.State.HostNetworkInterfacesHash
	require.NotEmpty(t, hash2)
	require.Equal(t, hash1, hash2)

	err = sp.pullData()
	require.NoError(t, err)

	// The interfaces should change.
	addrs, err = dbmodel.GetMachineNetworkInterfaceIPAddresses(db, dbmodel.MachineNetworkInterfaceIPAddressRelationInterface)
	require.NoError(t, err)
	require.Len(t, addrs, 5)

	require.NotNil(t, addrs[0].Interface)
	require.Equal(t, "eth0", addrs[0].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[0].Interface.Flags)
	require.Contains(t, addrs[0].IPAddress, "1.1.1.1")

	require.NotNil(t, addrs[1].Interface)
	require.Equal(t, "eth1", addrs[1].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[1].Interface.Flags)
	require.Contains(t, addrs[1].IPAddress, "2.2.2.2")

	require.NotNil(t, addrs[2].Interface)
	require.Equal(t, "eth0", addrs[2].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[2].Interface.Flags)
	require.Contains(t, addrs[2].IPAddress, "3.3.3.3")

	require.NotNil(t, addrs[3].Interface)
	require.Equal(t, "eth1", addrs[3].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[3].Interface.Flags)
	require.Contains(t, addrs[3].IPAddress, "4.4.4.4")

	require.NotNil(t, addrs[4].Interface)
	require.Equal(t, "eth2", addrs[4].Interface.Name)
	require.EqualValues(t, net.FlagUp, addrs[4].Interface.Flags)
	require.Contains(t, addrs[4].IPAddress, "5.5.5.5")

	// The hash should change.
	machine, err = dbmodel.GetMachineByID(db, m.ID)
	require.NoError(t, err)
	require.NotNil(t, machine)

	hash3 := machine.State.HostNetworkInterfacesHash
	require.NotEmpty(t, hash3)
	require.NotEqual(t, hash1, hash3)
}

// Check if puller correctly pulls data from an agent that can communicate only
// with the Kea CA and cannot connect directly to the daemons.
func TestStatePullerPullDataFromLegacyAgent(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// prepare fake agents
	fa := agentcommtest.NewFakeAgents(func(callNo int, daemon agentcomm.ControlledDaemon, response []any) {
		switch callNo {
		case 0:
			// Call to Kea CA to retrieve daemons.
			r := response[0].(*keactrl.Response)
			r.Arguments = []byte(`{ "Control-agent": {
				"control-sockets": {
					"dhcp4": {
						"socket-type": "unix",
						"socket-name": "/var/run/kea/kea4-ctrl-socket"
					}
				}
			} }`)
		case 1:
			// Call to old Kea DHCP to retrieve its state.
			versionResponse := response[0].(*kea.VersionGetResponse)
			versionResponse.Result = keactrl.ResponseError
			versionResponse.Text = "server is likely to be offline"
			configGetResponse := response[1].(*keactrl.Response)
			configGetResponse.Result = keactrl.ResponseError
			configGetResponse.Text = "server is likely to be offline"
		case 2:
			// Call to old Kea CA to retrieve its state.
			versionResponse := response[0].(*kea.VersionGetResponse)
			versionResponse.Result = keactrl.ResponseError
			versionResponse.Text = "server is likely to be offline"
			configGetResponse := response[1].(*keactrl.Response)
			configGetResponse.Result = keactrl.ResponseError
			configGetResponse.Text = "server is likely to be offline"
		case 3:
			// Call to Kea CA to retrieve its state.
			versionResponse := response[0].(*kea.VersionGetResponse)
			versionResponse.Result = keactrl.ResponseSuccess
			versionResponse.Text = "2.4.0"
			configGetResponse := response[1].(*keactrl.Response)
			configGetResponse.Result = keactrl.ResponseSuccess
			configGetResponse.Arguments = []byte(`{ "Control-agent": {} }`)
		case 4:
			// Call to Kea DHCPv4 to retrieve its state.
			versionResponse := response[0].(*kea.VersionGetResponse)
			versionResponse.Result = keactrl.ResponseSuccess
			versionResponse.Text = "2.4.0"
			configGetResponse := response[1].(*keactrl.Response)
			configGetResponse.Result = keactrl.ResponseSuccess
			configGetResponse.Arguments = []byte(`{ "Dhcp4": {} }`)
			statusGetResponse := response[2].(*kea.StatusGetResponse)
			statusGetResponse.Result = keactrl.ResponseSuccess
			statusGetResponse.Arguments = &kea.StatusGetRespArgs{}
		default:
			require.FailNow(t, "unexpected call number to fake agents")
		}
	}, nil)
	fa.MachineState = &agentcomm.State{
		// Legacy agent version.
		AgentVersion: "2.2.0",
		Daemons: []*agentcomm.Daemon{
			{
				Name: daemonname.Bind9,
				AccessPoints: []dbmodel.AccessPoint{
					{
						Type:    dbmodel.AccessPointControl,
						Address: "203.0.113.123",
						Port:    124,
						Key:     "abcd",
					},
					{
						Type:    dbmodel.AccessPointStatistics,
						Address: "203.0.113.123",
						Port:    5678,
					},
				},
			},
			{
				Name: daemonname.PDNS,
				AccessPoints: []dbmodel.AccessPoint{{
					Type:    dbmodel.AccessPointControl,
					Address: "203.0.113.123",
					Port:    134,
					Key:     "abcd",
				}},
			},
			{
				Name: daemonname.CA,
				AccessPoints: []dbmodel.AccessPoint{{
					Type:    dbmodel.AccessPointControl,
					Address: "203.0.113.123",
					Port:    1234,
				}},
			},
		},
	}

	// prepare fake event center
	fec := &storktest.FakeEventCenter{}

	// fake config review dispatcher
	fd := &storktest.FakeDispatcher{}

	dm, err := dnsop.NewManager(&daemonstest.ManagerAccessorsWrapper{
		DB:     db,
		Agents: fa,
	})
	require.NoError(t, err)

	// add one machine with one kea daemon
	m := &dbmodel.Machine{
		ID:         0,
		Address:    "localhost",
		AgentPort:  8080,
		Authorized: true,
	}
	err = dbmodel.AddMachine(db, m)
	require.NoError(t, err)
	require.NotEqual(t, 0, m.ID)

	// DHCPv4 daemon.
	d := dbmodel.NewDaemon(m, daemonname.DHCPv4, true, []*dbmodel.AccessPoint{{
		Type:    dbmodel.AccessPointControl,
		Address: "203.0.113.111",
		Port:    1234,
		Key:     "",
	}})
	err = d.SetKeaConfigFromJSON([]byte(`{"Dhcp4": { }}`))
	require.NoError(t, err)
	err = dbmodel.AddDaemon(db, d)
	require.NoError(t, err)
	require.NotEqual(t, 0, d.ID)

	// CA daemon.
	d = dbmodel.NewDaemon(m, daemonname.CA, true, []*dbmodel.AccessPoint{{
		Type:    dbmodel.AccessPointControl,
		Address: "203.0.113.111",
		Port:    1234,
		Key:     "",
	}})
	err = d.SetKeaConfigFromJSON([]byte(`{"Control-agent": { }}`))
	require.NoError(t, err)
	err = dbmodel.AddDaemon(db, d)
	require.NoError(t, err)
	require.NotEqual(t, 0, d.ID)

	// set one setting that is needed by puller
	setting := dbmodel.Setting{
		Name:    "state_puller_interval",
		ValType: dbmodel.SettingValTypeInt,
		Value:   "60",
	}
	_, err = db.Model(&setting).Insert()
	require.NoError(t, err)

	// prepare stats puller
	sp, err := NewStatePuller(StatePullerState{
		DB:                         db,
		Agents:                     fa,
		EventCenter:                fec,
		ReviewDispatcher:           fd,
		DHCPOptionDefinitionLookup: dbmodel.NewDHCPOptionDefinitionLookup(),
		DNSManager:                 dm,
	})
	require.NoError(t, err)
	// shutdown state puller at the end
	defer sp.Shutdown()

	// invoke pulling state
	err = sp.pullData()
	require.NoError(t, err)

	// check if daemons have been updated correctly
	daemons, err := dbmodel.GetAllDaemons(db)
	require.NoError(t, err)
	require.Len(t, daemons, 6)
	sort.Slice(daemons, func(i, j int) bool {
		return daemons[i].ID < daemons[j].ID
	})

	// Check the detected daemons.
	require.Equal(t, daemons[0].Name, daemonname.DHCPv4)
	require.Equal(t, daemons[0].AccessPoints[0].Address, "203.0.113.111")
	require.Equal(t, daemons[1].Name, daemonname.CA)
	require.Equal(t, daemons[1].AccessPoints[0].Address, "203.0.113.111")
	require.Equal(t, daemons[2].Name, daemonname.CA)
	require.Equal(t, daemons[2].AccessPoints[0].Address, "203.0.113.123")
	require.Equal(t, daemons[3].Name, daemonname.DHCPv4)
	require.Equal(t, daemons[3].AccessPoints[0].Address, "203.0.113.123")
	require.Equal(t, daemons[4].Name, daemonname.Bind9)
	require.Equal(t, daemons[5].Name, daemonname.PDNS)
}

// Test that puller correctly recognizes an addition of access points.
func TestStatePullerAddAccessPoint(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	_ = dbmodel.InitializeSettings(db, 0)

	machine, err := dbmodeltest.NewMachine(db)
	require.NoError(t, err)

	daemonWrapper, err := machine.NewKeaDHCPv4Server()
	require.NoError(t, err)
	require.NoError(t, daemonWrapper.Configure(`{ "Dhcp4": {} }`))
	daemonDB, err := daemonWrapper.GetDaemon()
	require.NoError(t, err)
	daemonGRPC := &agentcomm.Daemon{
		Name: daemonname.DHCPv4,
		// new control access point is added
		AccessPoints: []dbmodel.AccessPoint{
			*daemonDB.AccessPoints[0],
			{
				Type:     dbmodel.AccessPointControl,
				Address:  "/var/run/kea/kea4-ctrl-socket",
				Protocol: protocoltype.Socket,
			},
		},
	}

	fa := agentcommtest.NewFakeAgents(nil, nil)
	fa.MachineState = &agentcomm.State{
		AgentVersion: "2.4.0",
		Daemons:      []*agentcomm.Daemon{daemonGRPC},
	}
	fec := &storktest.FakeEventCenter{}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	fd := NewMockDispatcher(ctrl)
	fd.EXPECT().BeginReview(gomock.Any(), gomock.Any(), gomock.Any())

	dm := NewMockManager(ctrl)
	dm.EXPECT().PopulateMachineIPAddressCache().Return(nil)

	sp, err := NewStatePuller(StatePullerState{
		DB:                         db,
		Agents:                     fa,
		EventCenter:                fec,
		ReviewDispatcher:           fd,
		DHCPOptionDefinitionLookup: dbmodel.NewDHCPOptionDefinitionLookup(),
		DNSManager:                 dm,
	})
	require.NoError(t, err)
	defer sp.Shutdown()

	// Act
	err = sp.pullData()

	// Assert
	require.Len(t, daemonDB.AccessPoints, 1)
	require.NoError(t, err)

	daemons, err := dbmodel.GetAllDaemons(db)
	require.NoError(t, err)
	require.Len(t, daemons, 1)
	daemon := daemons[0]
	require.Equal(t, daemonDB.ID, daemon.ID)
	require.Len(t, daemon.AccessPoints, 2)
	// Old access point is preserved.
	require.Equal(t, daemonDB.AccessPoints[0].ID, daemon.AccessPoints[0].ID)
	// New access point has been added.
	require.Equal(t, "/var/run/kea/kea4-ctrl-socket", daemon.AccessPoints[1].Address)
	require.Equal(t, protocoltype.Socket, daemon.AccessPoints[1].Protocol)
}

// Test that the puller correctly recognizes an access point modifications.
func TestStatePullerModifyAccessPoint(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	_ = dbmodel.InitializeSettings(db, 0)

	machine, err := dbmodeltest.NewMachine(db)
	require.NoError(t, err)

	daemonWrapper, err := machine.NewKeaCA()
	require.NoError(t, err)
	require.NoError(t, daemonWrapper.Configure(`{ "Control-agent": {} }`))
	daemonDB, err := daemonWrapper.GetDaemon()
	require.NoError(t, err)
	daemonGRPC := &agentcomm.Daemon{
		Name: daemonDB.Name,
		// the protocol is downgraded to HTTP
		AccessPoints: []dbmodel.AccessPoint{{
			Type:     daemonDB.AccessPoints[0].Type,
			Address:  daemonDB.AccessPoints[0].Address,
			Port:     daemonDB.AccessPoints[0].Port,
			Protocol: protocoltype.HTTP,
		}},
	}

	fa := agentcommtest.NewFakeAgents(nil, nil)
	fa.MachineState = &agentcomm.State{
		AgentVersion: "2.4.0",
		Daemons:      []*agentcomm.Daemon{daemonGRPC},
	}
	fec := &storktest.FakeEventCenter{}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	fd := NewMockDispatcher(ctrl)
	fd.EXPECT().BeginReview(gomock.Any(), gomock.Any(), gomock.Any())

	dm := NewMockManager(ctrl)
	dm.EXPECT().PopulateMachineIPAddressCache().Return(nil)

	sp, err := NewStatePuller(StatePullerState{
		DB:                         db,
		Agents:                     fa,
		EventCenter:                fec,
		ReviewDispatcher:           fd,
		DHCPOptionDefinitionLookup: dbmodel.NewDHCPOptionDefinitionLookup(),
		DNSManager:                 dm,
	})
	require.NoError(t, err)
	defer sp.Shutdown()

	// Act
	err = sp.pullData()

	// Assert
	require.Equal(t, protocoltype.HTTPS, daemonDB.AccessPoints[0].Protocol)
	require.NoError(t, err)

	daemons, err := dbmodel.GetAllDaemons(db)
	require.NoError(t, err)
	require.Len(t, daemons, 1)
	daemon := daemons[0]
	require.Equal(t, daemonDB.ID, daemon.ID)
	require.Len(t, daemon.AccessPoints, 1)
	// The protocol has been downgraded to HTTP but the access point has the same ID.
	require.Equal(t, protocoltype.HTTP, daemon.AccessPoints[0].Protocol)
	require.Equal(t, daemonDB.AccessPoints[0].ID, daemon.AccessPoints[0].ID)
}

// Test that the puller correctly recognizes a deleted access point.
func TestStatePullerDeleteAccessPoint(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	_ = dbmodel.InitializeSettings(db, 0)

	machine, err := dbmodeltest.NewMachine(db)
	require.NoError(t, err)

	daemonWrapper, err := machine.NewBind9Daemon()
	require.NoError(t, err)
	daemonDB, err := daemonWrapper.GetDaemon()
	require.NoError(t, err)
	daemonGRPC := &agentcomm.Daemon{
		Name: daemonname.Bind9,
		// the control endpoint is disabled
		AccessPoints: []dbmodel.AccessPoint{
			*daemonDB.AccessPoints[1],
		},
	}

	fa := agentcommtest.NewFakeAgents(nil, nil)
	fa.MachineState = &agentcomm.State{
		AgentVersion: "2.4.0",
		Daemons:      []*agentcomm.Daemon{daemonGRPC},
	}
	fec := &storktest.FakeEventCenter{}

	dm, err := dnsop.NewManager(&daemonstest.ManagerAccessorsWrapper{
		DB:     db,
		Agents: fa,
	})
	require.NoError(t, err)

	sp, err := NewStatePuller(StatePullerState{
		DB:                         db,
		Agents:                     fa,
		EventCenter:                fec,
		ReviewDispatcher:           nil,
		DHCPOptionDefinitionLookup: dbmodel.NewDHCPOptionDefinitionLookup(),
		DNSManager:                 dm,
	})
	require.NoError(t, err)
	defer sp.Shutdown()

	// Act
	err = sp.pullData()

	// Assert
	require.Len(t, daemonDB.AccessPoints, 2)
	require.Equal(t, dbmodel.AccessPointControl, daemonDB.AccessPoints[0].Type)
	require.NoError(t, err)

	daemons, err := dbmodel.GetAllDaemons(db)
	require.NoError(t, err)
	daemon := daemons[0]
	require.Equal(t, daemonDB.ID, daemon.ID)
	// One access point has been removed.
	require.Len(t, daemon.AccessPoints, 1)
	require.Equal(t, dbmodel.AccessPointStatistics, daemon.AccessPoints[0].Type)
}

// Check daemonCompare.
func TestDaemonCompare(t *testing.T) {
	// no access points so equal
	dbDaemon := &dbmodel.Daemon{}
	grpcDaemon := &agentcomm.Daemon{}
	require.True(t, daemonCompare(dbDaemon, grpcDaemon))

	// access point only in dbDaemon so not equal
	dbDaemon.AccessPoints = []*dbmodel.AccessPoint{{
		Type:     dbmodel.AccessPointControl,
		Address:  "203.0.113.111",
		Port:     1234,
		Key:      "abcd",
		Protocol: protocoltype.HTTPS,
	}}
	require.False(t, daemonCompare(dbDaemon, grpcDaemon))

	// the same access points so equal
	grpcDaemon.AccessPoints = []dbmodel.AccessPoint{{
		Type:     dbmodel.AccessPointControl,
		Address:  "203.0.113.111",
		Port:     1234,
		Key:      "abcd",
		Protocol: protocoltype.HTTPS,
	}}
	require.True(t, daemonCompare(dbDaemon, grpcDaemon))

	// different ports so not equal
	dbDaemon.AccessPoints[0].Port = 4321
	require.False(t, daemonCompare(dbDaemon, grpcDaemon))

	// same second access point added to both daemons so equal
	dbDaemon.AccessPoints = append(dbDaemon.AccessPoints, &dbmodel.AccessPoint{
		Type:     dbmodel.AccessPointControl,
		Address:  "203.0.113.111",
		Port:     5678,
		Protocol: protocoltype.HTTP,
	})
	grpcDaemon.AccessPoints = append(grpcDaemon.AccessPoints, dbmodel.AccessPoint{
		Type:     dbmodel.AccessPointControl,
		Address:  "203.0.113.111",
		Port:     5678,
		Protocol: protocoltype.HTTP,
	})
	require.True(t, daemonCompare(dbDaemon, grpcDaemon))

	// the protocol has been promoted to HTTPS but the daemons are still
	// considered equal
	grpcDaemon.AccessPoints[1].Protocol = protocoltype.HTTPS
	require.True(t, daemonCompare(dbDaemon, grpcDaemon))

	// new access point added to grpcDaemon but not to dbDaemon but they still
	// have a common access point so they are considered equal
	grpcDaemon.AccessPoints = append(grpcDaemon.AccessPoints, dbmodel.AccessPoint{
		Type:     dbmodel.AccessPointControl,
		Address:  "203.0.113.125",
		Port:     6789,
		Protocol: protocoltype.HTTP,
	})
	require.True(t, daemonCompare(dbDaemon, grpcDaemon))
}

// Test that the puller updates access points of daemons.
func TestUpdateAccessPoints(t *testing.T) {
	t.Run("No access points", func(t *testing.T) {
		// Arrange
		dbDaemon := &dbmodel.Daemon{}
		grpcDaemon := &agentcomm.Daemon{}

		// Act
		updateAccessPoints(dbDaemon, grpcDaemon)

		// Assert
		require.Empty(t, dbDaemon.AccessPoints)
		require.Empty(t, grpcDaemon.AccessPoints)
	})

	t.Run("Remove access points", func(t *testing.T) {
		// Arrange
		dbDaemon := &dbmodel.Daemon{AccessPoints: []*dbmodel.AccessPoint{{
			Type:     dbmodel.AccessPointControl,
			Address:  "203.0.113.111",
			Port:     1234,
			Key:      "abcd",
			Protocol: protocoltype.HTTPS,
		}}}
		grpcDaemon := &agentcomm.Daemon{}

		// Act
		updateAccessPoints(dbDaemon, grpcDaemon)

		// Assert
		require.Empty(t, dbDaemon.AccessPoints)
		require.Empty(t, grpcDaemon.AccessPoints)
	})

	t.Run("Add access points", func(t *testing.T) {
		// Arrange
		dbDaemon := &dbmodel.Daemon{}
		grpcDaemon := &agentcomm.Daemon{AccessPoints: []dbmodel.AccessPoint{{
			Type:     dbmodel.AccessPointControl,
			Address:  "203.0.113.111",
			Port:     1234,
			Key:      "abcd",
			Protocol: protocoltype.HTTPS,
		}}}

		// Act
		updateAccessPoints(dbDaemon, grpcDaemon)

		// Assert
		require.Len(t, dbDaemon.AccessPoints, 1)
		require.Equal(t, dbDaemon.AccessPoints[0].Type, dbmodel.AccessPointControl)
		require.Equal(t, dbDaemon.AccessPoints[0].Address, "203.0.113.111")
		require.EqualValues(t, dbDaemon.AccessPoints[0].Port, 1234)
		require.Equal(t, dbDaemon.AccessPoints[0].Key, "abcd")
		require.Equal(t, dbDaemon.AccessPoints[0].Protocol, protocoltype.HTTPS)
		require.Len(t, grpcDaemon.AccessPoints, 1)
	})

	t.Run("Update access points", func(t *testing.T) {
		// Arrange
		dbDaemon := &dbmodel.Daemon{AccessPoints: []*dbmodel.AccessPoint{{
			ID:       42,
			Type:     dbmodel.AccessPointControl,
			Address:  "203.0.113.111",
			Port:     1234,
			Key:      "abcd",
			Protocol: protocoltype.HTTPS,
		}}}
		grpcDaemon := &agentcomm.Daemon{AccessPoints: []dbmodel.AccessPoint{{
			Type:     dbmodel.AccessPointControl,
			Address:  "203.0.113.111",
			Port:     1234,
			Key:      "foo",
			Protocol: protocoltype.HTTP,
		}}}

		// Act
		updateAccessPoints(dbDaemon, grpcDaemon)

		// Assert
		require.Len(t, dbDaemon.AccessPoints, 1)
		require.EqualValues(t, 42, dbDaemon.AccessPoints[0].ID)
		require.EqualValues(t, dbDaemon.AccessPoints[0].Port, 1234)
		require.Equal(t, dbDaemon.AccessPoints[0].Key, "foo")
		require.Equal(t, dbDaemon.AccessPoints[0].Protocol, protocoltype.HTTP)
	})

	t.Run("Change a port", func(t *testing.T) {
		// Arrange
		dbDaemon := &dbmodel.Daemon{AccessPoints: []*dbmodel.AccessPoint{{
			ID:       42,
			Type:     dbmodel.AccessPointControl,
			Address:  "203.0.113.111",
			Port:     1234,
			Protocol: protocoltype.HTTP,
		}}}
		grpcDaemon := &agentcomm.Daemon{AccessPoints: []dbmodel.AccessPoint{{
			Type:     dbmodel.AccessPointControl,
			Address:  "203.0.113.111",
			Port:     4321,
			Protocol: protocoltype.HTTP,
		}}}

		// Act
		updateAccessPoints(dbDaemon, grpcDaemon)

		// Assert
		require.Len(t, dbDaemon.AccessPoints, 1)
		require.Zero(t, dbDaemon.AccessPoints[0].ID)
		require.EqualValues(t, dbDaemon.AccessPoints[0].Port, 4321)
	})

	t.Run("two access points", func(t *testing.T) {
		// Arrange
		dbDaemon := &dbmodel.Daemon{AccessPoints: []*dbmodel.AccessPoint{{
			ID:       42,
			Type:     dbmodel.AccessPointControl,
			Address:  "203.0.113.111",
			Port:     1234,
			Protocol: protocoltype.HTTP,
		}}}
		grpcDaemon := &agentcomm.Daemon{AccessPoints: []dbmodel.AccessPoint{
			{
				Type:     dbmodel.AccessPointControl,
				Address:  "203.0.113.111",
				Port:     1234,
				Protocol: protocoltype.HTTP,
			},
			{
				Type:     dbmodel.AccessPointControl,
				Address:  "203.0.113.124",
				Port:     5678,
				Protocol: protocoltype.HTTPS,
			},
		}}

		// Act
		updateAccessPoints(dbDaemon, grpcDaemon)

		// Assert
		require.Len(t, dbDaemon.AccessPoints, 2)
		require.Equal(t, dbDaemon.AccessPoints[0].Type, dbmodel.AccessPointControl)
		require.Equal(t, dbDaemon.AccessPoints[0].Address, "203.0.113.111")
		require.EqualValues(t, dbDaemon.AccessPoints[0].Port, 1234)
		require.Equal(t, dbDaemon.AccessPoints[0].Protocol, protocoltype.HTTP)
		require.EqualValues(t, 42, dbDaemon.AccessPoints[0].ID)
		require.Equal(t, dbDaemon.AccessPoints[1].Type, dbmodel.AccessPointControl)
		require.Equal(t, dbDaemon.AccessPoints[1].Address, "203.0.113.124")
		require.EqualValues(t, dbDaemon.AccessPoints[1].Port, 5678)
		require.Equal(t, dbDaemon.AccessPoints[1].Protocol, protocoltype.HTTPS)
		require.Zero(t, dbDaemon.AccessPoints[1].ID)
	})
}

// Test that new configuration review is scheduled when a daemon's
// configuration has changed or when review dispatcher's checkers
// have changed.
func TestConditionallyBeginKeaConfigReviews(t *testing.T) {
	daemon := dbmodel.NewDaemon(&dbmodel.Machine{}, daemonname.DHCPv4, true, []*dbmodel.AccessPoint{})
	err := daemon.SetKeaConfigFromJSON([]byte(`{"Dhcp4": { }}`))
	require.NoError(t, err)
	state := kea.DaemonStateMeta{IsConfigChanged: true}

	dispatcher := &storktest.FakeDispatcher{}

	// New daemon. The review should be initiated.
	conditionallyBeginKeaConfigReviews(daemon, state, dispatcher, false)
	require.Len(t, dispatcher.CallLog, 1)
	require.Equal(t, "BeginReview", dispatcher.CallLog[0].CallName)
	daemon.ConfigReview = &dbmodel.ConfigReview{}

	// IsConfigChanged is still true. The review should be performed again.
	conditionallyBeginKeaConfigReviews(daemon, state, dispatcher, false)
	require.Len(t, dispatcher.CallLog, 2)
	require.Equal(t, "BeginReview", dispatcher.CallLog[1].CallName)

	// Neither daemon's configuration nor dispatcher's signature
	// have changed. The review should not be performed.
	state.IsConfigChanged = false
	conditionallyBeginKeaConfigReviews(daemon, state, dispatcher, false)
	require.Len(t, dispatcher.CallLog, 3)
	require.Equal(t, "GetSignature", dispatcher.CallLog[2].CallName)

	// Modify the dispatcher's signature. It should result in
	// another config review.
	dispatcher.Signature = "new signature"
	conditionallyBeginKeaConfigReviews(daemon, state, dispatcher, false)
	require.Len(t, dispatcher.CallLog, 5)
	require.Equal(t, "GetSignature", dispatcher.CallLog[3].CallName)
	require.Equal(t, "BeginReview", dispatcher.CallLog[4].CallName)

	// Stork Agent configuration changed. The review should be performed again.
	conditionallyBeginKeaConfigReviews(daemon, state, dispatcher, true)
	require.Len(t, dispatcher.CallLog, 7)
	require.Equal(t, "GetSignature", dispatcher.CallLog[5].CallName)
	require.Equal(t, "BeginReview", dispatcher.CallLog[6].CallName)
	require.Len(t, dispatcher.CallLog[6].Triggers, 2)
	require.Equal(t, configreview.StorkAgentConfigModified, dispatcher.CallLog[6].Triggers[0])
	require.Equal(t, configreview.ConfigModified, dispatcher.CallLog[6].Triggers[1])
}

// Test that concurrent pulls should not cause data duplication.
func TestStatePullerConcurrentPulls(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// prepare fake agents
	fa := agentcommtest.NewFakeAgents(createKeaMockForAccessPointChange(t), nil)

	fa.MachineState = &agentcomm.State{
		AgentVersion: "2.4.0",
		Daemons: []*agentcomm.Daemon{
			{
				Name: daemonname.DHCPv4,
				// access point is changing from 203.0.113.111 to 203.0.113.123
				AccessPoints: []dbmodel.AccessPoint{{
					Type:    dbmodel.AccessPointControl,
					Address: "203.0.113.123",
					Port:    1234,
				}},
			},
			{
				Name: daemonname.Bind9,
				AccessPoints: []dbmodel.AccessPoint{
					{
						Type:    dbmodel.AccessPointControl,
						Address: "203.0.113.123",
						Port:    124,
						Key:     "abcd",
					},
					{
						Type:    dbmodel.AccessPointStatistics,
						Address: "203.0.113.123",
						Port:    5678,
					},
				},
			},
			{
				Name: daemonname.PDNS,
				AccessPoints: []dbmodel.AccessPoint{{
					Type:    dbmodel.AccessPointControl,
					Address: "203.0.113.123",
					Port:    134,
					Key:     "abcd",
				}},
			},
			{
				Name: daemonname.CA,
				AccessPoints: []dbmodel.AccessPoint{{
					Type:    dbmodel.AccessPointControl,
					Address: "203.0.113.111",
					Port:    5678,
				}},
			},
		},
	}

	// prepare fake event center
	fec := &storktest.FakeEventCenter{}

	// Ensure that the puller initiated configuration review for the Kea daemons.
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	fd := NewMockDispatcher(ctrl)

	fd.EXPECT().BeginReview(gomock.Cond(func(daemon *dbmodel.Daemon) bool {
		return daemon.Name == daemonname.CA
	}), gomock.Any(), gomock.Any()).MinTimes(1)
	fd.EXPECT().BeginReview(gomock.Cond(func(daemon *dbmodel.Daemon) bool {
		return daemon.Name == daemonname.DHCPv4 && daemon.AccessPoints[0].Address == "203.0.113.111"
	}), gomock.Any(), gomock.Any()).MinTimes(1)
	fd.EXPECT().BeginReview(gomock.Cond(func(daemon *dbmodel.Daemon) bool {
		return daemon.Name == daemonname.DHCPv4 && daemon.AccessPoints[0].Address == "203.0.113.123"
	}), gomock.Any(), gomock.Any()).MinTimes(1)

	dm, err := dnsop.NewManager(&daemonstest.ManagerAccessorsWrapper{
		DB:     db,
		Agents: fa,
	})
	require.NoError(t, err)

	// add one machine with one kea daemon
	m := &dbmodel.Machine{
		ID:         0,
		Address:    "localhost",
		AgentPort:  8080,
		Authorized: true,
	}
	err = dbmodel.AddMachine(db, m)
	require.NoError(t, err)
	require.NotEqual(t, 0, m.ID)

	d := dbmodel.NewDaemon(m, daemonname.DHCPv4, true, []*dbmodel.AccessPoint{{
		Type:    dbmodel.AccessPointControl,
		Address: "203.0.113.111",
		Port:    1234,
		Key:     "",
	}})
	err = d.SetKeaConfigFromJSON([]byte(`{"Dhcp4": { }}`))
	require.NoError(t, err)
	err = dbmodel.AddDaemon(db, d)
	require.NoError(t, err)
	require.NotEqual(t, 0, d.ID)

	// Re-fetch the machine to get all references set up correctly.
	m, err = dbmodel.GetMachineByID(db, m.ID)
	require.NoError(t, err)

	err = dbmodel.InitializeSettings(db, 0)
	require.NoError(t, err)

	// prepare state puller
	sp, err := NewStatePuller(StatePullerState{
		DB:                         db,
		Agents:                     fa,
		EventCenter:                fec,
		ReviewDispatcher:           fd,
		DHCPOptionDefinitionLookup: dbmodel.NewDHCPOptionDefinitionLookup(),
		DNSManager:                 dm,
	})
	require.NoError(t, err)
	// shutdown state puller at the end
	defer sp.Shutdown()

	// invoke pulling state concurrently
	// run as a puller iteration
	var wg sync.WaitGroup
	wg.Go(func() {
		err = sp.pullData()
		require.NoError(t, err)
	})
	for range 10 {
		wg.Go(func() {
			machine, err := sp.UpdateMachineAndDaemonsState(t.Context(), m.ID)
			require.NoError(t, err)
			require.NotNil(t, machine)
			require.Len(t, machine.Daemons, 5)
		})
	}
	wg.Wait()

	// check if daemons have been updated correctly
	daemons, err := dbmodel.GetAllDaemons(db)
	require.NoError(t, err)
	require.Len(t, daemons, 5)

	var keaDaemons []*dbmodel.Daemon
	for _, daemon := range daemons {
		if daemon.Name == daemonname.DHCPv4 {
			keaDaemons = append(keaDaemons, &daemon)
		}
	}
	sort.Slice(keaDaemons, func(i, j int) bool {
		return keaDaemons[i].ID < keaDaemons[j].ID
	})

	require.Len(t, keaDaemons, 2)
	// The daemon with access point before change. It's no longer active but
	// should still be in the database.
	require.Len(t, keaDaemons[0].AccessPoints, 1)
	require.EqualValues(t, keaDaemons[0].AccessPoints[0].Address, "203.0.113.111")
	require.False(t, keaDaemons[0].Active)
	// The daemon with updated access point.
	require.Len(t, keaDaemons[1].AccessPoints, 1)
	require.EqualValues(t, keaDaemons[1].AccessPoints[0].Address, "203.0.113.123")
	require.True(t, keaDaemons[1].Active)
}

// Test that subsequent daemon updates that state is unchanged don't trigger reviews.
func TestStatePullerReviewForSubsequentDaemonUpdatesWithTheSameState(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	_ = dbmodel.InitializeSettings(db, 0)

	kea, _ := dbmodeltest.NewKeaDHCPv4Server(db)
	_ = kea.Configure(`{ "Dhcp4": {} }`)
	daemon, _ := kea.GetDaemon()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fa := agentcommtest.NewFakeAgents(func(i int, cd agentcomm.ControlledDaemon, responses []any) {
		require.Equal(t, daemonname.DHCPv4, daemon.GetName(), "should be DHCPv4 daemon")
		// The DHCPv4 daemon with a new access point is online, so the
		// puller should be able to retrieve its state.
		r := responses[1].(*keactrl.Response)
		r.Arguments = []byte(`{ "Dhcp4": {} }`)
	}, nil)
	fec := &storktest.FakeEventCenter{}

	synctest.Test(t, func(t *testing.T) {
		fd := NewMockDispatcher(ctrl)
		// The review should start exactly one time.
		fd.EXPECT().
			BeginReview(gomock.Any(), gomock.Any(), gomock.Any()).
			Do(func(daemon *dbmodel.Daemon, triggers configreview.Triggers, callback configreview.CallbackFunc) {
				err := dbmodel.AddConfigReview(db, &dbmodel.ConfigReview{
					ConfigHash: daemon.KeaDaemon.ConfigHash,
					DaemonID:   daemon.ID,
					CreatedAt:  time.Now(),
					Signature:  "foo",
				})
				require.NoError(t, err)
			})
		fd.EXPECT().GetSignature().Return("foo")

		statePuller, err := NewStatePuller(StatePullerState{
			DB:                         db,
			Agents:                     fa,
			EventCenter:                fec,
			ReviewDispatcher:           fd,
			DHCPOptionDefinitionLookup: dbmodel.NewDHCPOptionDefinitionLookup(),
		})
		require.NoError(t, err)
		defer statePuller.Shutdown()

		// Act
		_, err1 := statePuller.UpdateMachineAndDaemonsState(t.Context(), daemon.MachineID)
		synctest.Wait()
		_, err2 := statePuller.UpdateMachineAndDaemonsState(t.Context(), daemon.MachineID)
		synctest.Wait()

		// Assert
		require.NoError(t, err1)
		require.NoError(t, err2)
	})
}
