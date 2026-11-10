package keaconfig

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	storkutil "isc.org/stork/util"
)

//go:generate mockgen -package=keaconfig_test -destination=addresspoolmock_test.go isc.org/stork/daemoncfg/kea AddressPool
//go:generate mockgen -package=keaconfig_test -destination=addresspoolaccessormock_test.go isc.org/stork/datamodel/dhcp AddressPoolAccessor

// Test parsing a pool address range, ensuring that the whitespace
// is removed between the lower bound and the upper bound.
func TestParseAddressPoolRange(t *testing.T) {
	input := `{
		"pool": "192.0.2.1 -   192.0.2.10"	
	}`
	var pool Pool
	err := json.Unmarshal([]byte(input), &pool)
	require.NoError(t, err)
	require.Equal(t, "192.0.2.1-192.0.2.10", pool.Pool)
}

// Test that a pool specified using the prefix notation is converted into
// the correct address range.
func TestParseAddressPoolPrefix(t *testing.T) {
	input := `{
		"pool": "192.1.0.0/16"
	}`
	var pool Pool
	err := json.Unmarshal([]byte(input), &pool)
	require.NoError(t, err)
	require.Equal(t, "192.1.0.0-192.1.255.255", pool.Pool)
}

// Test parsing an IPv6 address range, ensuring that the whitespace
// is removed between the lower bound and the upper bound.
func TestParseAddressPoolIPv6Range(t *testing.T) {
	input := `{
		"pool": "2001:db8:1:: - 2001:db8:1::ffff"
	}`
	var pool Pool
	err := json.Unmarshal([]byte(input), &pool)
	require.NoError(t, err)
	require.NoError(t, err)
	require.Equal(t, "2001:db8:1::-2001:db8:1::ffff", pool.Pool)
}

// Test that an IPv6 pool specified using the prefix notation is converted into
// the correct address range.
func TestParseAddressPoolIPv6Prefix(t *testing.T) {
	input := `{
		"pool": "3000::/64"
	}`
	var pool Pool
	err := json.Unmarshal([]byte(input), &pool)
	require.NoError(t, err)
	require.NoError(t, err)
	require.Equal(t, "3000::-3000::ffff:ffff:ffff:ffff", pool.Pool)
}

// Test that an error is returned when the parsed pool is invalid.
func TestParseAddressPoolInvalidRange(t *testing.T) {
	input := `{
		"pool": "192.1.0.1"
	}`
	var pool Pool
	err := json.Unmarshal([]byte(input), &pool)
	require.Error(t, err)
}

// Test that an error is returned when the parsed pool is empty.
func TestParseAddressPoolEmptyRange(t *testing.T) {
	input := `{
		"pool": ""
	}`
	var pool Pool
	err := json.Unmarshal([]byte(input), &pool)
	require.Error(t, err)
}

// Test that unknown parameters are parsed correctly.
func TestParseAddressPoolWithUnknownParameters(t *testing.T) {
	input := `{
		"pool": "192.0.2.1-192.0.2.254",
		"foo": "bar",
		"baz": "qux"
	}`
	var pool Pool
	err := json.Unmarshal([]byte(input), &pool)
	require.NoError(t, err)
	require.Equal(t, "192.0.2.1-192.0.2.254", pool.Pool)
	require.NotNil(t, pool.UnknownParameters)
	require.Len(t, pool.UnknownParameters, 2)
	require.Equal(t, "bar", pool.UnknownParameters["foo"])
	require.Equal(t, "qux", pool.UnknownParameters["baz"])
}

// Test that unknown parameters are marshalled correctly.
func TestMarshalAddressPoolWithUnknownParameters(t *testing.T) {
	pool := Pool{
		PoolKnownParameters: PoolKnownParameters{
			Pool: "192.0.2.1-192.0.2.254",
		},
		UnknownParameters: map[string]any{
			"foo": "bar",
			"baz": "qux",
		},
	}
	marshalled, err := json.Marshal(pool)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"pool": "192.0.2.1-192.0.2.254",
		"foo": "bar",
		"baz": "qux"
	}`, string(marshalled))
}

// Test retrieving the address pool boundaries.
func TestAddressPoolGetBoundaries(t *testing.T) {
	pool := Pool{
		PoolKnownParameters: PoolKnownParameters{
			Pool: "192.0.2.1-192.0.2.254",
		},
	}
	lb, ub, err := pool.GetBoundaries()
	require.NoError(t, err)
	require.Equal(t, "192.0.2.1", lb.String())
	require.Equal(t, "192.0.2.254", ub.String())
}

// Test that an error is returned upon an attempt to retrieve the address
// bool boundaries when the lower bound is invalid.
func TestAddressPoolGetBoundariesLowerBoundError(t *testing.T) {
	pool := Pool{
		PoolKnownParameters: PoolKnownParameters{
			Pool: "192.0.2.X-192.0.2.254",
		},
	}
	_, _, err := pool.GetBoundaries()
	require.Error(t, err)
}

// Test that an error is returned upon an attempt to retrieve the address
// bool boundaries when the upper bound is invalid.
func TestAddressPoolGetBoundariesUpperBoundError(t *testing.T) {
	pool := Pool{
		PoolKnownParameters: PoolKnownParameters{
			Pool: "192.0.2.1-192.0.2.",
		},
	}
	_, _, err := pool.GetBoundaries()
	require.Error(t, err)
}

// Test retrieving the pool parameters.
func TestAddressPoolGetParameters(t *testing.T) {
	pool := Pool{
		PoolKnownParameters: PoolKnownParameters{
			Pool:   "192.0.2.1-192.0.2.254",
			PoolID: 1234,
			ClientClassParameters: ClientClassParameters{
				ClientClass:               storkutil.Ptr("foo"),
				ClientClasses:             []string{"baz"},
				RequireClientClasses:      []string{"foo", "bar"},
				EvaluateAdditionalClasses: []string{"baz"},
			},
			DDNSParameters: DDNSParameters{
				DDNSGeneratedPrefix:        storkutil.Ptr("generated-prefix"),
				DDNSOverrideClientUpdate:   storkutil.Ptr(true),
				DDNSQualifyingSuffix:       storkutil.Ptr("pool.example.org"),
				DDNSOverrideNoUpdate:       storkutil.Ptr(false),
				DDNSReplaceClientName:      storkutil.Ptr("client-name"),
				DDNSSendUpdates:            nil,
				DDNSUpdateOnRenew:          storkutil.Ptr(true),
				DDNSUseConflictResolution:  storkutil.Ptr(false),
				DDNSConflictResolutionMode: storkutil.Ptr(""),
				DDNSTTLPercent:             storkutil.Ptr(float32(0.22)),
			},
		},
		UnknownParameters: map[string]any{
			"foo": "bar",
		},
	}
	params := pool.GetPoolParameters()
	require.NotNil(t, params)
	require.NotNil(t, params.ClientClass)
	require.Equal(t, "foo", *params.ClientClass)
	require.Len(t, params.ClientClasses, 1)
	require.Equal(t, "baz", params.ClientClasses[0])
	require.Len(t, params.RequireClientClasses, 2)
	require.Equal(t, "foo", params.RequireClientClasses[0])
	require.Equal(t, "bar", params.RequireClientClasses[1])
	require.Len(t, params.EvaluateAdditionalClasses, 1)
	require.Equal(t, "baz", params.EvaluateAdditionalClasses[0])
	require.EqualValues(t, "generated-prefix", *params.DDNSGeneratedPrefix)
	require.True(t, *params.DDNSOverrideClientUpdate)
	require.EqualValues(t, "pool.example.org", *params.DDNSQualifyingSuffix)
	require.False(t, *params.DDNSOverrideNoUpdate)
	require.EqualValues(t, "client-name", *params.DDNSReplaceClientName)
	require.Nil(t, params.DDNSSendUpdates)
	require.True(t, *params.DDNSUpdateOnRenew)
	require.False(t, *params.DDNSUseConflictResolution)
	require.Empty(t, *params.DDNSConflictResolutionMode)
	require.InDelta(t, 0.22, *params.DDNSTTLPercent, 1e-7)
	require.EqualValues(t, 1234, params.PoolID)
	require.NotNil(t, params.UnknownParameters)
	require.Len(t, params.UnknownParameters, 1)
	require.Equal(t, "bar", params.UnknownParameters["foo"])
}

// Test that an empty set of parameters can be retrieved.
func TestAddressPoolGetNoParameters(t *testing.T) {
	pool := Pool{
		PoolKnownParameters: PoolKnownParameters{
			Pool: "192.0.2.1-192.0.2.254",
		},
	}
	params := pool.GetPoolParameters()
	require.NotNil(t, params)
	require.Nil(t, params.ClientClass)
	require.Empty(t, params.ClientClasses)
	require.Empty(t, params.RequireClientClasses)
	require.Empty(t, params.EvaluateAdditionalClasses)
	require.Nil(t, params.DDNSQualifyingSuffix)
	require.Zero(t, params.PoolID)
}
