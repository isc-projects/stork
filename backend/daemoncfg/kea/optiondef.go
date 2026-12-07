package keaconfig

import (
	"encoding/json"
	"strings"

	"github.com/pkg/errors"
	dhcpmodel "isc.org/stork/datamodel/dhcp"
)

// DHCP option type enum, as defined in Kea.
type DHCPOptionType = string

// Valid DHCP option types.
const (
	EmptyOption       DHCPOptionType = "empty"
	StringOption      DHCPOptionType = "string"
	BoolOption        DHCPOptionType = "bool"
	Uint8Option       DHCPOptionType = "uint8"
	Uint16Option      DHCPOptionType = "uint16"
	Uint32Option      DHCPOptionType = "uint32"
	Int8Option        DHCPOptionType = "int8"
	Int16Option       DHCPOptionType = "int16"
	Int32Option       DHCPOptionType = "int32"
	IPv4AddressOption DHCPOptionType = "ipv4-address"
	IPv6AddressOption DHCPOptionType = "ipv6-address"
	IPv6PrefixOption  DHCPOptionType = "ipv6-prefix"
	PsidOption        DHCPOptionType = "psid"
	FqdnOption        DHCPOptionType = "fqdn"
	TupleOption       DHCPOptionType = "tuple"
	RecordOption      DHCPOptionType = "record"
)

// Slice of the DHCP option type with a custom JSON marshaller. Kea specifies
// the record types in a DHCP option definition as a string with types
// delimited by a comma (with optional space).
// This type ensures that the record-types member is convenient to use and
// compliant with the Kea format.
type dhcpOptionTypes []DHCPOptionType

var (
	_ json.Marshaler   = (*dhcpOptionTypes)(nil)
	_ json.Unmarshaler = (*dhcpOptionTypes)(nil)
)

// Marshals the DHCP option types into a single, comma-delimited string.
func (t dhcpOptionTypes) MarshalJSON() (out []byte, err error) {
	if t == nil {
		out, err := json.Marshal(nil)
		return out, errors.WithStack(err)
	}
	str := strings.Join(t, ", ")
	out, err = json.Marshal(str)
	return out, errors.WithStack(err)
}

// Unmarshals the DHCP option types from a single, comma-delimited string or
// the array of strings.
//
// Kea specifies the record types as a comma-separated values in a single
// string but Stork stores the record types of the standard DHCP options as
// array of strings (see common/std_dhcpv4_option_def.json and
// common/std_dhcpv6_option_def.json files). Both formats are unmarshaled into
// the same type @dhcpOptionDefinition.
func (t *dhcpOptionTypes) UnmarshalJSON(data []byte) (err error) {
	if data == nil {
		*t = nil
		return
	}

	// Stork standard DHCP option definition.
	var types []DHCPOptionType
	if err = json.Unmarshal(data, &types); err == nil {
		*t = types
		return
	}

	// Kea DHCP option definition.
	var str string
	if err = json.Unmarshal(data, &str); err != nil {
		return
	}
	if str == "" {
		*t = dhcpOptionTypes{}
		return
	}

	values := strings.Split(str, ",")
	for i, value := range values {
		values[i] = strings.TrimSpace(value)
	}
	*t = values
	return
}

// DHCP option definition in the format used by Kea.
type dhcpOptionDefinition struct {
	Array       bool            `json:"array,omitempty"`
	Code        uint16          `json:"code"`
	Encapsulate string          `json:"encapsulate"`
	Name        string          `json:"name"`
	RecordTypes dhcpOptionTypes `json:"record-types"`
	Space       string          `json:"space"`
	OptionType  DHCPOptionType  `json:"type"`
}

// DHCP option definition interface.
type DHCPOptionDefinition interface {
	GetArray() bool
	GetCode() uint16
	GetEncapsulate() string
	GetName() string
	GetRecordTypes() []DHCPOptionType
	GetSpace() string
	GetType() DHCPOptionType
}

// An interface to a structure providing option definition lookup capabilities.
type DHCPOptionDefinitionLookup interface {
	// Checks if a definition of the specified option exists for the
	// given daemon.
	DefinitionExists(int64, dhcpmodel.DHCPOptionAccessor) bool
	// Searches for an option definition for the specified daemon ID and option value.
	Find(int64, dhcpmodel.DHCPOptionAccessor) DHCPOptionDefinition
}

// Checks if the option is an array (has an array of option fields).
func (def dhcpOptionDefinition) GetArray() bool {
	return def.Array
}

// Returns option code.
func (def dhcpOptionDefinition) GetCode() uint16 {
	return def.Code
}

// Returns option space encapsulated by the option.
func (def dhcpOptionDefinition) GetEncapsulate() string {
	return def.Encapsulate
}

// Returns option name.
func (def dhcpOptionDefinition) GetName() string {
	return def.Name
}

// Returns record types (when an option is a record of different fields).
func (def dhcpOptionDefinition) GetRecordTypes() []DHCPOptionType {
	return def.RecordTypes
}

// Returns option space.
func (def dhcpOptionDefinition) GetSpace() string {
	return def.Space
}

// Returns option type.
func (def dhcpOptionDefinition) GetType() DHCPOptionType {
	return def.OptionType
}

// Given the option definition, find field type at specified position.
// First option field has position 0. If the position is out of bounds,
// the second returned parameter is false and the option field type
// is empty. For an empty option this function always returns false and
// empty option field type.
func GetDHCPOptionDefinitionFieldType(def DHCPOptionDefinition, position int) (dhcpmodel.DHCPOptionFieldType, bool) {
	switch def.GetType() {
	case EmptyOption:
		return "", false
	case RecordOption:
		recordTypes := def.GetRecordTypes()
		// Empty record types is theoretically impossible because Kea doesn't
		// allow it. However, let's be safe and check. Also, if it is not an
		// array and the position is out of the record boundaries, return
		// false.
		if len(recordTypes) == 0 || (!def.GetArray() && (position > len(recordTypes)-1)) {
			return "", false
		}
		// Per Kea's own semantics, "array" on a record option means the
		// *last* field type in the record repeats for any positions beyond
		// the record's fixed fields (e.g. a mandatory flag followed by an
		// arbitrary number of addresses) - the whole record does not cycle
		// back to its first field type.
		recordPosition := position
		if recordPosition >= len(recordTypes) {
			recordPosition = len(recordTypes) - 1
		}
		return recordTypes[recordPosition], true
	default:
		if position > 0 && !def.GetArray() {
			return "", false
		}
		return def.GetType(), true
	}
}
