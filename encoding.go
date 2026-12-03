package uuid

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

func (uuid UUID) MarshalText() ([]byte, error) { return encodeHex(make([]byte, 36), uuid), nil }

func (uuid *UUID) UnmarshalText(data []byte) error {
	id, err := ParseBytes(data)
	if err == nil {
		*uuid = id
	}
	return err
}

func (uuid UUID) MarshalBinary() ([]byte, error) { return uuid[:], nil }

func (uuid *UUID) UnmarshalBinary(data []byte) error {
	if len(data) != 16 {
		return fmt.Errorf("invalid UUID (got %d bytes)", len(data))
	}
	copy(uuid[:], data)
	return nil
}

func (uuid *UUID) Scan(src interface{}) error {
	switch src := src.(type) {
	case nil:
	case string:
		if src != "" {
			id, err := Parse(src)
			if err != nil {
				return fmt.Errorf("Scan: %v", err)
			}
			*uuid = id
		}
	case []byte:
		if len(src) != 16 {
			return uuid.Scan(string(src))
		}
		copy(uuid[:], src)
	default:
		return fmt.Errorf("Scan: unable to scan type %T into UUID", src)
	}
	return nil
}

func (uuid UUID) Value() (driver.Value, error) { return uuid.String(), nil }

var jsonNull = []byte("null")

type NullUUID struct {
	UUID  UUID
	Valid bool
}

func (nu *NullUUID) Scan(value interface{}) error {
	if value == nil {
		*nu = NullUUID{UUID: Nil}
		return nil
	}
	err := nu.UUID.Scan(value)
	nu.Valid = err == nil
	return err
}

func (nu NullUUID) Value() (driver.Value, error) {
	if nu.Valid {
		return nu.UUID.Value()
	}
	return nil, nil
}

func (nu NullUUID) MarshalBinary() ([]byte, error) {
	if nu.Valid {
		return nu.UUID[:], nil
	}
	return nil, nil
}

// UnmarshalBinary does not touch nu when it fails.
func (nu *NullUUID) UnmarshalBinary(data []byte) error {
	id, err := FromBytes(data)
	if err == nil {
		*nu = NullUUID{id, true}
	}
	return err
}

func (nu NullUUID) MarshalText() ([]byte, error) {
	if nu.Valid {
		return nu.UUID.MarshalText()
	}
	return jsonNull, nil
}

func (nu *NullUUID) UnmarshalText(data []byte) error {
	err := nu.UUID.UnmarshalText(data)
	nu.Valid = err == nil
	return err
}

func (nu NullUUID) MarshalJSON() ([]byte, error) {
	if nu.Valid {
		return json.Marshal(nu.UUID)
	}
	return jsonNull, nil
}

func (nu *NullUUID) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, jsonNull) {
		*nu = NullUUID{}
		return nil
	}
	err := json.Unmarshal(data, &nu.UUID)
	nu.Valid = err == nil
	return err
}
