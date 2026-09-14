package keaconfig_test

import (
	"encoding/json"
	"fmt"
	"testing"

	require "github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	keaconfig "isc.org/stork/daemoncfg/kea"
	dhcpmodel "isc.org/stork/datamodel/dhcp"
	storkutil "isc.org/stork/util"
)

//go:generate go tool mockgen -package=keaconfig_test -destination=optionmock_test.go isc.org/stork/datamodel/dhcp DHCPOptionAccessor

// DHCP option field used in the tests implementing the DHCPOptionField
// interface.
type testDHCPOptionField struct {
	fieldType string
	values    []interface{}
}

// DHCP option used in the tests implementing the DHCPOption interface.
type testDHCPOption struct {
	alwaysSend        bool
	neverSend         bool
	code              uint16
	encapsulate       string
	fields            []testDHCPOptionField
	name              string
	space             string
	unknownParameters map[string]any
}

// Convenience function creating new testDHCPOption instance.
func newTestDHCPOptionField(fieldType string, values ...interface{}) *testDHCPOptionField {
	return &testDHCPOptionField{
		fieldType: fieldType,
		values:    values,
	}
}

// Returns option field type.
func (field testDHCPOptionField) GetFieldType() string {
	return field.fieldType
}

// Returns option field values.
func (field testDHCPOptionField) GetValues() []interface{} {
	return field.values
}

// Checks if the option is always returned to a DHCP client, regardless
// if the client has requested it or not.
func (option testDHCPOption) IsAlwaysSend() bool {
	return option.alwaysSend
}

// Checks if the option should never be returned to a DHCP client.
func (option testDHCPOption) IsNeverSend() bool {
	return option.neverSend
}

// Returns option code.
func (option testDHCPOption) GetCode() uint16 {
	return option.code
}

// Returns an encapsulated option space name.
func (option testDHCPOption) GetEncapsulate() string {
	return option.encapsulate
}

// Returns option fields belonging to the option.
func (option testDHCPOption) GetFields() (returnedFields []dhcpmodel.DHCPOptionFieldAccessor) {
	for _, field := range option.fields {
		returnedFields = append(returnedFields, field)
	}
	return returnedFields
}

// Returns option name.
func (option testDHCPOption) GetName() string {
	return option.name
}

// Returns option space name.
func (option testDHCPOption) GetSpace() string {
	return option.space
}

// Returns option universe (i.e., IPv4 or IPv6).
func (option testDHCPOption) GetUniverse() storkutil.IPType {
	return storkutil.IPv4
}

// Returns a list of client classes associated with this option.
func (option testDHCPOption) GetClientClasses() []string {
	return []string{"foo", "bar"}
}

// Returns unknown (unsupported by Stork) parameters.
func (option testDHCPOption) GetUnknownParameters() map[string]any {
	return option.unknownParameters
}

// Test parsing a option-data item from Kea.
func TestUnmarshalSingleOptionData(t *testing.T) {
	jsonInput := `
	{
		"always-send": true,
		"never-send": true,
		"code": 1600,
		"csv-format": true,
		"data": "foo.example.org",
		"name": "bar",
		"space": "foobar",
		"unknown-parameter": "foo"
	}`
	option := keaconfig.SingleOptionData{}
	err := json.Unmarshal([]byte(jsonInput), &option)
	require.NoError(t, err)
	require.True(t, option.AlwaysSend)
	require.True(t, option.NeverSend)
	require.EqualValues(t, 1600, option.Code)
	require.True(t, option.CSVFormat)
	require.Equal(t, "foo.example.org", option.Data)
	require.Equal(t, "foobar", option.Space)
	require.Equal(t, "bar", option.Name)
	require.Equal(t, map[string]any{
		"unknown-parameter": "foo",
	}, option.UnknownParameters)
}

// Test marshalling a option-data item to Kea.
func TestMarshalSingleOptionData(t *testing.T) {
	option := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			AlwaysSend: true,
			NeverSend:  true,
			Code:       1600,
			CSVFormat:  true,
			Data:       "foo.example.org",
			Name:       "bar",
			Space:      "foobar",
		},
		UnknownParameters: map[string]any{
			"unknown-parameter": "foo",
		},
	}
	marshalled, err := json.Marshal(option)
	require.NoError(t, err)
	require.JSONEq(t, `
	{
		"always-send": true,
		"never-send": true,
		"code": 1600,
		"csv-format": true,
		"data": "foo.example.org",
		"name": "bar",
		"space": "foobar",
		"unknown-parameter": "foo"
	}`, string(marshalled))
}

// Test that a DHCP option in the Kea format is created from the Stork's
// option representation. It creates an option with many different option
// fields and simulates the case that a definition for this option exists.
func TestCreateSingleOptionDataMultipleFields(t *testing.T) {
	option := &testDHCPOption{
		alwaysSend:  true,
		neverSend:   true,
		code:        1600,
		encapsulate: "foo",
		fields: []testDHCPOptionField{
			{
				fieldType: "uint8",
				values:    []interface{}{123},
			},
			{
				fieldType: "uint16",
				values:    []interface{}{234},
			},
			{
				fieldType: "uint32",
				values:    []interface{}{369},
			},
			{
				fieldType: "int8",
				values:    []interface{}{-123},
			},
			{
				fieldType: "int16",
				values:    []interface{}{-234},
			},
			{
				fieldType: "int32",
				values:    []interface{}{-369},
			},
			{
				fieldType: "bool",
				values:    []interface{}{true},
			},
			{
				fieldType: "ipv4-address",
				values:    []interface{}{"192.0.2.1"},
			},
			{
				fieldType: "ipv6-address",
				values:    []interface{}{"3000:12::"},
			},
			{
				fieldType: "ipv6-prefix",
				values:    []interface{}{"3001::", 64},
			},
			{
				fieldType: "psid",
				values:    []interface{}{1644, 12},
			},
			{
				fieldType: "fqdn",
				values:    []interface{}{"foobar.example.org"},
			},
			{
				fieldType: "string",
				values:    []interface{}{"foobar"},
			},
		},
		name:  "bar",
		space: "foobar",
		unknownParameters: map[string]any{
			"foo": "bar",
		},
	}

	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().DefinitionExists(gomock.Any(), gomock.Any()).Return(true)

	// Convert the option from the Stork to Kea format.
	data, err := keaconfig.CreateSingleOptionData(1, lookup, option)
	require.NoError(t, err)
	require.NotNil(t, data)

	// Make sure that the conversion was correct.
	require.True(t, data.AlwaysSend)
	require.True(t, data.NeverSend)
	require.EqualValues(t, 1600, data.Code)
	require.True(t, data.CSVFormat)
	require.Equal(t, "foobar", data.Space)
	require.Equal(t, "bar", data.Name)
	require.Equal(t, map[string]any{
		"foo": "bar",
	}, data.UnknownParameters)

	// Make sure that the option data were set correctly.
	require.Equal(t, "123,234,369,-123,-234,-369,true,192.0.2.1,3000:12::,3001::/64,1644/12,foobar.example.org,foobar", data.Data)
}

// Test the option conversion from the Stork to Kea format when the option
// comprises a field in the binary format.
func TestCreateSingleOptionDataBinaryField(t *testing.T) {
	option := &testDHCPOption{
		code: 1678,
		fields: []testDHCPOptionField{
			{
				fieldType: "binary",
				values:    []interface{}{"01:02:03:04"},
			},
		},
	}

	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().DefinitionExists(gomock.Any(), gomock.Any()).Return(true)

	// Convert the option from the Stork to Kea format.
	data, err := keaconfig.CreateSingleOptionData(1, lookup, option)
	require.NoError(t, err)
	require.NotNil(t, data)

	// Make sure the option was converted ok.
	require.False(t, data.AlwaysSend)
	require.EqualValues(t, 1678, data.Code)
	require.True(t, data.CSVFormat)
	require.Empty(t, data.Space)
	require.Empty(t, data.Name)
	require.Nil(t, data.UnknownParameters)

	// The colons should have been sanitized.
	require.Equal(t, "01020304", data.Data)
}

// Test that a DHCP option in the Kea format is created from the Stork's
// option representation. It creates an option with many different option
// fields and simulates the case that a definition for this DOES NOT exist.
func TestCreateSingleOptionDataNoDefinition(t *testing.T) {
	option := &testDHCPOption{
		alwaysSend:  true,
		neverSend:   true,
		code:        16,
		encapsulate: "foobar",
		fields: []testDHCPOptionField{
			{
				fieldType: "uint8",
				values:    []interface{}{123},
			},
			{
				fieldType: "uint16",
				values:    []interface{}{234},
			},
			{
				fieldType: "uint32",
				values:    []interface{}{369},
			},
			{
				fieldType: "int8",
				values:    []interface{}{-123},
			},
			{
				fieldType: "int16",
				values:    []interface{}{-234},
			},
			{
				fieldType: "int32",
				values:    []interface{}{-369},
			},
			{
				fieldType: "bool",
				values:    []interface{}{true},
			},
			{
				fieldType: "ipv4-address",
				values:    []interface{}{"192.0.2.1"},
			},
			{
				fieldType: "ipv6-address",
				values:    []interface{}{"3000:12::"},
			},
			{
				fieldType: "ipv6-prefix",
				values:    []interface{}{"3001::", 64},
			},
			{
				fieldType: "psid",
				values:    []interface{}{1644, 12},
			},
			{
				fieldType: "fqdn",
				values:    []interface{}{"foobar.example.org"},
			},
			{
				fieldType: "string",
				values:    []interface{}{"foobar"},
			},
		},
		name:  "bar",
		space: "foo",
	}

	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().DefinitionExists(gomock.Any(), gomock.Any()).Return(false)

	// Convert the option from the Stork to Kea format.
	data, err := keaconfig.CreateSingleOptionData(1, lookup, option)
	require.NoError(t, err)
	require.NotNil(t, data)

	// Make sure that the conversion was correct.
	require.True(t, data.AlwaysSend)
	require.True(t, data.NeverSend)
	require.EqualValues(t, 16, data.Code)
	require.False(t, data.CSVFormat)
	require.Equal(t, "foo", data.Space)
	require.Equal(t, "bar", data.Name)

	// Make sure that the option data were converted to the hex format.
	require.Equal(t, "7B00EA0000017185FF16FFFFFE8F01C0000201300000120000000000000000000000003001000000000000000000000000000040066C0C06666F6F626172076578616D706C65036F7267666F6F626172", data.Data)
}

// Test that an option received from Kea is correctly parsed into the Stork's
// representation of an option.
func TestCreateDHCPOptionCSV(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			AlwaysSend: true,
			NeverSend:  true,
			Code:       244,
			CSVFormat:  true,
			Data:       "192.0.2.1, xyz, true, 1020, 3000::/64, 90/2, foobar.example.com., 2001:db8:1::12, -5",
			Name:       "foo",
			Space:      "bar",
		},
		UnknownParameters: map[string]any{
			"foo": "bar",
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil)
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv4, lookup)
	require.NoError(t, err)
	require.True(t, option.IsAlwaysSend())
	require.True(t, option.IsNeverSend())
	require.EqualValues(t, 244, option.GetCode())
	require.Equal(t, "foo", option.GetName())
	require.Equal(t, "bar", option.GetSpace())
	require.Equal(t, storkutil.IPv4, option.GetUniverse())
	require.Equal(t, "bar.244", option.GetEncapsulate())
	require.Equal(t, map[string]any{
		"foo": "bar",
	}, option.GetUnknownParameters())

	fields := option.GetFields()
	require.Len(t, fields, 9)
	require.Equal(t, dhcpmodel.IPv4AddressField, fields[0].GetFieldType())
	require.Len(t, fields[0].GetValues(), 1)
	require.Equal(t, "192.0.2.1", fields[0].GetValues()[0])

	require.Equal(t, dhcpmodel.StringField, fields[1].GetFieldType())
	require.Len(t, fields[1].GetValues(), 1)
	require.Equal(t, "xyz", fields[1].GetValues()[0])

	require.Equal(t, dhcpmodel.BoolField, fields[2].GetFieldType())
	require.Len(t, fields[2].GetValues(), 1)
	require.Equal(t, true, fields[2].GetValues()[0])

	require.Equal(t, dhcpmodel.Uint32Field, fields[3].GetFieldType())
	require.Len(t, fields[1].GetValues(), 1)
	require.EqualValues(t, 1020, fields[3].GetValues()[0])

	require.Equal(t, dhcpmodel.IPv6PrefixField, fields[4].GetFieldType())
	require.Len(t, fields[4].GetValues(), 2)
	require.Equal(t, "3000::", fields[4].GetValues()[0])
	require.EqualValues(t, 64, fields[4].GetValues()[1])

	require.Equal(t, dhcpmodel.PsidField, fields[5].GetFieldType())
	require.Len(t, fields[5].GetValues(), 2)
	require.EqualValues(t, 90, fields[5].GetValues()[0])
	require.EqualValues(t, 2, fields[5].GetValues()[1])

	require.Equal(t, dhcpmodel.FqdnField, fields[6].GetFieldType())
	require.Len(t, fields[6].GetValues(), 1)
	require.EqualValues(t, "foobar.example.com.", fields[6].GetValues()[0])

	require.Equal(t, dhcpmodel.IPv6AddressField, fields[7].GetFieldType())
	require.Len(t, fields[7].GetValues(), 1)
	require.EqualValues(t, "2001:db8:1::12", fields[7].GetValues()[0])

	require.Equal(t, dhcpmodel.Int32Field, fields[8].GetFieldType())
	require.Len(t, fields[8].GetValues(), 1)
	require.EqualValues(t, -5, fields[8].GetValues()[0])
}

// Test that a bare "0" or "1" value in an option with no known definition is
// inferred as a number rather than a boolean. Regression test for a bug
// where such a value (e.g. the encoding-type field of the sip-servers
// option, code 120, whose CSV data looks like "1, 172.24.0.12") was
// misidentified as a bool. Stork then round-tripped it back to Kea as the
// literal string "true"/"false" on the next subnet update (e.g. when only
// renaming the subnet), which Kea rejected with "unable to convert the
// value 'true' to integer data type". Kea's own bool parser
// (OptionDefinition::convertToBool) accepts "0"/"1" as valid booleans too,
// so there is no way to distinguish a genuinely boolean field from a
// numeric one without a known definition; inferDHCPOptionField checks the
// numeric types first for this reason. This is safe even for a genuinely
// boolean field with an unknown definition, since Kea accepts "0"/"1" for
// a real boolean option just as readily as "true"/"false".
func TestCreateDHCPOptionCSVNumericZeroOrOneNotBool(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			AlwaysSend: true,
			Code:       120,
			CSVFormat:  true,
			Data:       "1, 172.24.0.12",
			Name:       "sip-servers",
			Space:      "dhcp4",
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil)
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv4, lookup)
	require.NoError(t, err)

	fields := option.GetFields()
	require.Len(t, fields, 2)

	require.Equal(t, dhcpmodel.Uint32Field, fields[0].GetFieldType())
	require.Len(t, fields[0].GetValues(), 1)
	require.EqualValues(t, 1, fields[0].GetValues()[0])

	require.Equal(t, dhcpmodel.IPv4AddressField, fields[1].GetFieldType())
	require.Len(t, fields[1].GetValues(), 1)
	require.Equal(t, "172.24.0.12", fields[1].GetValues()[0])
}

// Test that an option in a hex bytes format received from Kea is correctly parsed
// into the Stork's representation of an option.
func TestCreateDHCPOptionHex(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			AlwaysSend: false,
			NeverSend:  false,
			Code:       2048,
			CSVFormat:  false,
			Data:       "01 02 03 04 05 06 07 08 09 0A",
			Name:       "foobar",
			Space:      "baz",
		},
		UnknownParameters: map[string]any{
			"foo": "bar",
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil)
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv6, lookup)
	require.NoError(t, err)
	require.False(t, option.IsAlwaysSend())
	require.False(t, option.IsNeverSend())
	require.EqualValues(t, 2048, option.GetCode())
	require.Equal(t, "foobar", option.GetName())
	require.Equal(t, "baz", option.GetSpace())
	require.Equal(t, storkutil.IPv6, option.GetUniverse())
	require.Equal(t, "baz.2048", option.GetEncapsulate())
	require.Equal(t, map[string]any{
		"foo": "bar",
	}, option.GetUnknownParameters())

	fields := option.GetFields()
	require.Len(t, fields, 1)
	require.Equal(t, dhcpmodel.BinaryField, fields[0].GetFieldType())
	require.Len(t, fields[0].GetValues(), 1)
	require.Equal(t, "0102030405060708090A", fields[0].GetValues()[0])
}

// Test that an empty option received from Kea is correctly parsed into the
// Stork's representation of an option.
func TestCreateDHCPOptionEmpty(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			Code:      333,
			CSVFormat: true,
			Name:      "foobar",
			Space:     "baz",
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil)
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv6, lookup)
	require.NoError(t, err)
	require.False(t, option.IsAlwaysSend())
	require.False(t, option.IsNeverSend())
	require.EqualValues(t, 333, option.GetCode())
	require.Equal(t, "foobar", option.GetName())
	require.Equal(t, "baz", option.GetSpace())
	require.Equal(t, storkutil.IPv6, option.GetUniverse())
	require.Equal(t, "baz.333", option.GetEncapsulate())
	require.Nil(t, option.GetUnknownParameters())
	require.Empty(t, option.GetFields())
}

// Test encapsulated option space setting for top-level DHCPv4 options.
func TestCreateDHCPOptionEncapsulateDHCPv4TopLevel(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			Code:  253,
			Space: dhcpmodel.DHCPv4OptionSpace,
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil)
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv4, lookup)
	require.NoError(t, err)
	require.Equal(t, "option-253", option.GetEncapsulate())
}

// Test encapsulated option space setting for DHCPv4 suboptions.
func TestCreateDHCPOptionEncapsulateDHCPv4Suboption(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			Code:  1,
			Space: "option-253",
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil)
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv4, lookup)
	require.NoError(t, err)
	require.Equal(t, "option-253.1", option.GetEncapsulate())
}

// Test encapsulated option space setting for top-level DHCPv6 options.
func TestCreateDHCPOptionEncapsulateDHCPv6TopLevel(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			Code:  1024,
			Space: dhcpmodel.DHCPv6OptionSpace,
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil)
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv6, lookup)
	require.NoError(t, err)
	require.Equal(t, "option-1024", option.GetEncapsulate())
}

// Test encapsulated option space setting for DHCPv6 suboptions.
func TestCreateDHCPOptionEncapsulateDHCPv6Suboption(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			Code:  1,
			Space: "option-1024",
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil)
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv6, lookup)
	require.NoError(t, err)
	require.Equal(t, "option-1024.1", option.GetEncapsulate())
}

// Test that a standard option definition is used for setting the
// encapsulated option space and setting the option field types.
func TestCreateStandardDHCPOption(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			Code:      89,
			CSVFormat: true,
			Data:      "10, 9, 6, 192.0.2.1, 3000::/64",
			Name:      "s46-rule",
			Space:     "s46-cont-mape-options",
		},
		UnknownParameters: map[string]any{
			"foo": "bar",
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	stdLookup := keaconfig.NewStdDHCPOptionDefinitionLookup()
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(stdLookup.FindByCodeSpace(optionData.Code, optionData.Space, storkutil.IPv6))
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv6, lookup)
	require.NoError(t, err)
	require.NotNil(t, option)
	require.False(t, option.IsAlwaysSend())
	require.EqualValues(t, 89, option.GetCode())
	require.Equal(t, "s46-rule", option.GetName())
	require.Equal(t, "s46-cont-mape-options", option.GetSpace())
	require.Equal(t, "s46-rule-options", option.GetEncapsulate())
	require.Equal(t, storkutil.IPv6, option.GetUniverse())
	require.Equal(t, map[string]any{
		"foo": "bar",
	}, option.GetUnknownParameters())

	fields := option.GetFields()
	require.Len(t, fields, 5)
	require.Equal(t, dhcpmodel.Uint8Field, fields[0].GetFieldType())
	require.Len(t, fields[0].GetValues(), 1)
	require.EqualValues(t, 10, fields[0].GetValues()[0])
	require.Equal(t, dhcpmodel.Uint8Field, fields[1].GetFieldType())
	require.Len(t, fields[1].GetValues(), 1)
	require.EqualValues(t, 9, fields[1].GetValues()[0])
	require.Equal(t, dhcpmodel.Uint8Field, fields[2].GetFieldType())
	require.Len(t, fields[2].GetValues(), 1)
	require.EqualValues(t, 6, fields[2].GetValues()[0])
	require.Equal(t, dhcpmodel.IPv4AddressField, fields[3].GetFieldType())
	require.Len(t, fields[3].GetValues(), 1)
	require.Equal(t, "192.0.2.1", fields[3].GetValues()[0])
	require.Equal(t, dhcpmodel.IPv6PrefixField, fields[4].GetFieldType())
	require.Len(t, fields[4].GetValues(), 2)
	require.Equal(t, "3000::", fields[4].GetValues()[0])
	require.Equal(t, 64, fields[4].GetValues()[1])
}

// Test that an option instance is successfully created using an option
// definition with binary field types.
func TestCreateStandardDHCPOptionBinary(t *testing.T) {
	optionData := keaconfig.SingleOptionData{
		SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
			Code:      97,
			CSVFormat: true,
			Data:      "1, 010203040102",
			Name:      "uuid-guid",
			Space:     "dhcp4",
		},
	}
	controller := gomock.NewController(t)
	defer controller.Finish()
	lookup := NewMockDHCPOptionDefinitionLookup(controller)
	stdLookup := keaconfig.NewStdDHCPOptionDefinitionLookup()
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(stdLookup.FindByCodeSpace(optionData.Code, optionData.Space, storkutil.IPv4))
	option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv4, lookup)
	require.NoError(t, err)
	require.NotNil(t, option)
	require.False(t, option.IsAlwaysSend())
	require.EqualValues(t, 97, option.GetCode())
	require.Equal(t, "uuid-guid", option.GetName())
	require.Equal(t, "dhcp4", option.GetSpace())
	require.Empty(t, option.GetEncapsulate())
	require.Equal(t, storkutil.IPv4, option.GetUniverse())

	fields := option.GetFields()
	require.Len(t, fields, 2)
	require.Equal(t, dhcpmodel.Uint8Field, fields[0].GetFieldType())
	require.Len(t, fields[0].GetValues(), 1)
	require.EqualValues(t, 1, fields[0].GetValues()[0])
	require.Equal(t, dhcpmodel.BinaryField, fields[1].GetFieldType())
	require.Len(t, fields[1].GetValues(), 1)
	require.EqualValues(t, "010203040102", fields[1].GetValues()[0])
}

// Test that the option data is correctly split by a comma. It must honor the
// backslash escaping and not split the comma in such cases.
func TestSplitByComma(t *testing.T) {
	cases := []string{
		"1,2,3",
		"1, 2, 3",
		"1\\,2,3",
		"1\\\\,2,3",
		"1\\\\\\,2,3",
		"EST5EDT4\\,M3.2.0/02:00\\,M11.1.0/02:00",
		"1,2\\",
		"",
		"\\",
		"1\\t,2",
	}

	expected := [][]string{
		{"1", "2", "3"},
		{"1", "2", "3"},
		{"1,2", "3"},
		{"1\\,2", "3"},
		{"1\\\\,2", "3"},
		{"EST5EDT4,M3.2.0/02:00,M11.1.0/02:00"},
		{"1", "2\\"},
		{},
		{"\\"},
		{"1\\t", "2"},
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	definition := NewMockDHCPOptionDefinition(ctrl)
	definition.EXPECT().GetEncapsulate().Return("foo").AnyTimes()
	definition.EXPECT().GetType().Return(dhcpmodel.StringField).AnyTimes()
	definition.EXPECT().GetRecordTypes().Return([]string{dhcpmodel.StringField}).AnyTimes()
	definition.EXPECT().GetArray().Return(true).AnyTimes()
	lookup := NewMockDHCPOptionDefinitionLookup(ctrl)
	lookup.EXPECT().Find(gomock.Any(), gomock.Any()).Return(definition).AnyTimes()

	for i, c := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			optionData := keaconfig.SingleOptionData{
				SingleOptionDataKnownParameters: keaconfig.SingleOptionDataKnownParameters{
					Code: 42, CSVFormat: true, Name: "foo-bar", Space: "dhcp4",
					Data: c,
				},
			}

			option, err := keaconfig.CreateDHCPOption(optionData, storkutil.IPv4, lookup)
			require.NoError(t, err)
			fields := option.GetFields()
			require.Len(t, fields, len(expected[i]))
			for j, f := range fields {
				values := f.GetValues()
				require.Len(t, values, 1)
				require.Equal(t, expected[i][j], values[0])
			}
		})
	}
}
