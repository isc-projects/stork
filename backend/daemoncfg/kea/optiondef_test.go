package keaconfig

import (
	"encoding/json"
	"testing"

	require "github.com/stretchr/testify/require"
	dhcpmodel "isc.org/stork/datamodel/dhcp"
)

//go:generate go tool mockgen -package=keaconfig_test -destination=optiondefmock_test.go isc.org/stork/daemoncfg/kea DHCPOptionDefinition
//go:generate go tool mockgen -package=keaconfig_test -destination=optiondeflookupmock_test.go isc.org/stork/daemoncfg/kea DHCPOptionDefinitionLookup

// Test DHCPOptionDefinition interface.
func TestDHCPOptionDefinition(t *testing.T) {
	def := &dhcpOptionDefinition{
		Array:       true,
		Code:        12,
		Encapsulate: "foo",
		Name:        "baz",
		RecordTypes: []DHCPOptionType{
			Uint8Option,
		},
		Space:      "bar",
		OptionType: RecordOption,
	}
	require.NotNil(t, def)
	require.True(t, def.GetArray())
	require.EqualValues(t, 12, def.GetCode())
	require.Equal(t, "foo", def.GetEncapsulate())
	require.Equal(t, "baz", def.GetName())
	require.Len(t, def.GetRecordTypes(), 1)
	require.Equal(t, Uint8Option, def.GetRecordTypes()[0])
	require.Equal(t, "bar", def.GetSpace())
	require.Equal(t, RecordOption, def.GetType())
}

// Check that option field type is not returned for an empty option.
func TestDHCPOptionDefinitionFieldTypeEmpty(t *testing.T) {
	def := &dhcpOptionDefinition{
		OptionType: EmptyOption,
	}
	for i := 0; i < 2; i++ {
		fieldType, ok := GetDHCPOptionDefinitionFieldType(def, i)
		require.False(t, ok)
		require.Empty(t, fieldType)
	}
}

// Check that option field type is returned for the simple option
// comprising a single option field and that it is not returned
// when the position is greater than 0.
func TestDHCPOptionDefinitionFieldTypeSimple(t *testing.T) {
	def := &dhcpOptionDefinition{
		OptionType: StringOption,
	}
	fieldType, ok := GetDHCPOptionDefinitionFieldType(def, 0)
	require.True(t, ok)
	require.Equal(t, dhcpmodel.StringField, fieldType)

	fieldType, ok = GetDHCPOptionDefinitionFieldType(def, 1)
	require.False(t, ok)
	require.Empty(t, fieldType)
}

// Check that the same option field type is returned regardless of
// the option for an option comprising an array.
func TestDHCPOptionDefinitionFieldTypeSimpleArray(t *testing.T) {
	def := &dhcpOptionDefinition{
		Array:      true,
		OptionType: Uint8Option,
	}
	for i := 0; i < 3; i++ {
		fieldType, ok := GetDHCPOptionDefinitionFieldType(def, i)
		require.True(t, ok)
		require.Equal(t, dhcpmodel.Uint8Field, fieldType)
	}
}

// Check that record option field types are returned for the option
// comprising an record of fields.
func TestDHCPOptionDefinitionFieldTypeRecord(t *testing.T) {
	def := &dhcpOptionDefinition{
		OptionType: RecordOption,
		RecordTypes: []DHCPOptionType{
			PsidOption,
			StringOption,
		},
	}
	fieldType, ok := GetDHCPOptionDefinitionFieldType(def, 0)
	require.True(t, ok)
	require.Equal(t, dhcpmodel.PsidField, fieldType)

	fieldType, ok = GetDHCPOptionDefinitionFieldType(def, 1)
	require.True(t, ok)
	require.Equal(t, dhcpmodel.StringField, fieldType)

	fieldType, ok = GetDHCPOptionDefinitionFieldType(def, 2)
	require.False(t, ok)
	require.Empty(t, fieldType)
}

// Check that option field types are returned for the option comprising
// a record with a trailing array field. Per Kea's own semantics, "array"
// on a record option means the *last* field type repeats for any values
// beyond the record's fixed fields; the record does not cycle back to its
// first field type. Regression test for a bug where slp-directory-agent
// (record-types "bool, ipv4-address", array) misidentified the third and
// later CSV values (meant to be additional ipv4-address values) as bool,
// because the record was wrapping back to position 0 via a modulo
// operation on every position, causing Stork to reject the entire subnet
// containing this option during a config pull.
func TestDHCPOptionDefinitionFieldTypeRecordArray(t *testing.T) {
	def := &dhcpOptionDefinition{
		Array:      true,
		OptionType: RecordOption,
		RecordTypes: []DHCPOptionType{
			BoolOption,
			IPv4AddressOption,
		},
	}
	fieldType, ok := GetDHCPOptionDefinitionFieldType(def, 0)
	require.True(t, ok)
	require.Equal(t, dhcpmodel.BoolField, fieldType)

	for i := 1; i < 5; i++ {
		fieldType, ok := GetDHCPOptionDefinitionFieldType(def, i)
		require.True(t, ok)
		require.Equal(t, dhcpmodel.IPv4AddressField, fieldType)
	}
}

// Check that false is returned for the record option that lacks
// actual record.
func TestDHCPOptionDefinitionFieldTypeRecordNoRecordTypes(t *testing.T) {
	def := &dhcpOptionDefinition{
		OptionType:  RecordOption,
		RecordTypes: []DHCPOptionType{},
	}

	fieldType, ok := GetDHCPOptionDefinitionFieldType(def, 0)
	require.False(t, ok)
	require.Empty(t, fieldType)
}

// Test that the DHCP option definition in Kea JSON format is unmarshalled
// properly.
func TestUnmarshalKeaDHCPOptionDefinition(t *testing.T) {
	// Arrange
	raw := `{
		"name": "foo",
		"code": 222,
		"type": "uint32",
		"array": true,
		"record-types": "ipv4-address, uint16, boolean, string",
		"space": "dhcp4",
		"encapsulate": "ABC"
	}`
	var definition dhcpOptionDefinition

	// Act
	err := json.Unmarshal([]byte(raw), &definition)

	// Assert
	require.NoError(t, err)
	require.Equal(t, "foo", definition.Name)
	require.EqualValues(t, 222, definition.Code)
	require.Equal(t, "uint32", definition.OptionType)
	require.True(t, definition.Array)
	require.Len(t, definition.RecordTypes, 4)
	require.Equal(t, "ipv4-address", definition.RecordTypes[0])
	require.Equal(t, "uint16", definition.RecordTypes[1])
	require.Equal(t, "boolean", definition.RecordTypes[2])
	require.Equal(t, "string", definition.RecordTypes[3])
	require.Equal(t, "dhcp4", definition.Space)
	require.Equal(t, "ABC", definition.Encapsulate)
}

// Test that the DHCP option definition in Stork JSON format is unmarshalled properly.
func TestUnmarshalStorkDHCPOptionDefinition(t *testing.T) {
	// Arrange
	raw := `{
		"name": "foo",
		"code": 222,
		"type": "uint32",
		"array": true,
		"record-types": ["ipv4-address", "uint16", "boolean", "string"],
		"space": "dhcp4",
		"encapsulate": "ABC"
	}`
	var definition dhcpOptionDefinition

	// Act
	err := json.Unmarshal([]byte(raw), &definition)

	// Assert
	require.NoError(t, err)
	require.Equal(t, "foo", definition.Name)
	require.EqualValues(t, 222, definition.Code)
	require.Equal(t, "uint32", definition.OptionType)
	require.True(t, definition.Array)
	require.Len(t, definition.RecordTypes, 4)
	require.Equal(t, "ipv4-address", definition.RecordTypes[0])
	require.Equal(t, "uint16", definition.RecordTypes[1])
	require.Equal(t, "boolean", definition.RecordTypes[2])
	require.Equal(t, "string", definition.RecordTypes[3])
	require.Equal(t, "dhcp4", definition.Space)
	require.Equal(t, "ABC", definition.Encapsulate)
}

// Test that the DHCP option definition is marshalled properly.
func TestMarshalKeaDHCPOptionDefinition(t *testing.T) {
	// Arrange
	definition := dhcpOptionDefinition{
		Name:        "foo",
		Code:        222,
		OptionType:  "uint32",
		Array:       true,
		RecordTypes: dhcpOptionTypes{"ipv4-address", "uint16", "boolean", "string"},
		Space:       "dhcp4",
		Encapsulate: "ABC",
	}

	// Act
	data, err := json.Marshal(&definition)

	// Assert
	require.NoError(t, err)
	require.JSONEq(t, `{
		"name": "foo",
		"code": 222,
		"type": "uint32",
		"array": true,
		"record-types": "ipv4-address, uint16, boolean, string",
		"space": "dhcp4",
		"encapsulate": "ABC"
	}`, string(data))
}

// Test that the option types are marshaled properly.
func TestMarshalDHCPOptionTypes(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		// Arrange
		var optionTypes dhcpOptionTypes = nil

		// Act
		data, err := json.Marshal(optionTypes)

		// Assert
		require.NoError(t, err)
		require.Equal(t, "null", string(data))
	})

	t.Run("empty", func(t *testing.T) {
		// Arrange
		optionTypes := dhcpOptionTypes{}

		// Act
		data, err := json.Marshal(optionTypes)

		// Assert
		require.NoError(t, err)
		require.Equal(t, `""`, string(data))
	})

	t.Run("single", func(t *testing.T) {
		// Arrange
		optionTypes := dhcpOptionTypes{"foo"}

		// Act
		data, err := json.Marshal(optionTypes)

		// Assert
		require.NoError(t, err)
		require.Equal(t, `"foo"`, string(data))
	})

	t.Run("multiple", func(t *testing.T) {
		// Arrange
		optionTypes := dhcpOptionTypes{"foo", "bar", "baz"}

		// Act
		data, err := json.Marshal(optionTypes)

		// Assert
		require.NoError(t, err)
		require.Equal(t, `"foo, bar, baz"`, string(data))
	})

	t.Run("duplicates", func(t *testing.T) {
		// Arrange
		optionTypes := dhcpOptionTypes{"foo", "foo"}

		// Act
		data, err := json.Marshal(optionTypes)

		// Assert
		require.NoError(t, err)
		require.Equal(t, `"foo, foo"`, string(data))
	})
}

// Test that the option types are unmarshaled properly.
func TestUnmarshalDHCPOptionTypes(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		// Arrange
		data := []byte(`null`)
		var optionTypes *dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Nil(t, optionTypes)
	})

	t.Run("empty", func(t *testing.T) {
		// Arrange
		data := []byte(`""`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Empty(t, optionTypes)
	})

	t.Run("single", func(t *testing.T) {
		// Arrange
		data := []byte(`"foo"`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Len(t, optionTypes, 1)
		require.Equal(t, "foo", optionTypes[0])
	})

	t.Run("multiple", func(t *testing.T) {
		// Arrange
		data := []byte(`"foo, bar, baz"`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Len(t, optionTypes, 3)
		require.Equal(t, "foo", optionTypes[0])
		require.Equal(t, "bar", optionTypes[1])
		require.Equal(t, "baz", optionTypes[2])
	})

	t.Run("duplicates", func(t *testing.T) {
		// Arrange
		data := []byte(`"foo, foo"`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Len(t, optionTypes, 2)
		require.Equal(t, "foo", optionTypes[0])
		require.Equal(t, "foo", optionTypes[1])
	})

	t.Run("comma surrounded by spaces", func(t *testing.T) {
		// Arrange
		data := []byte(`"foo  ,   bar"`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Len(t, optionTypes, 2)
		require.Equal(t, "foo", optionTypes[0])
		require.Equal(t, "bar", optionTypes[1])
	})

	t.Run("comma without space", func(t *testing.T) {
		// Arrange
		data := []byte(`"foo,bar"`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Len(t, optionTypes, 2)
		require.Equal(t, "foo", optionTypes[0])
		require.Equal(t, "bar", optionTypes[1])
	})

	t.Run("empty array", func(t *testing.T) {
		// Arrange
		data := []byte(`[]`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Empty(t, optionTypes)
	})

	t.Run("single item array", func(t *testing.T) {
		// Arrange
		data := []byte(`["foo"]`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Len(t, optionTypes, 1)
		require.Equal(t, "foo", optionTypes[0])
	})

	t.Run("multiple item array", func(t *testing.T) {
		// Arrange
		data := []byte(`["foo", "bar"]`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.NoError(t, err)
		require.Len(t, optionTypes, 2)
		require.Equal(t, "foo", optionTypes[0])
		require.Equal(t, "bar", optionTypes[1])
	})

	t.Run("invalid array", func(t *testing.T) {
		// Arrange
		data := []byte(`["foo", 42]`)
		var optionTypes dhcpOptionTypes

		// Act
		err := json.Unmarshal(data, &optionTypes)

		// Assert
		require.Error(t, err)
	})
}
