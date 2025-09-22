package utils

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// CustomTime defines a custom time type
type CustomTime struct {
    time.Time
}

// Layout for the custom time format
const customLayout = "2006-1-2 15:04:05"

// UnmarshalJSON parses JSON data into CustomTime
func (ct *CustomTime) UnmarshalJSON(b []byte) error {
    // Remove the quotes from the JSON string
    str := string(b[1 : len(b)-1])
    t, err := time.Parse(customLayout, str)
    if err != nil {
        return err
    }
    ct.Time = t
    return nil
}

// MarshalJSON converts CustomTime to JSON
func (ct CustomTime) MarshalJSON() ([]byte, error) {
    return []byte(fmt.Sprintf("\"%s\"", ct.Time.Format(customLayout))), nil
}

// Value prepares CustomTime for database storage
func (ct CustomTime) Value() (driver.Value, error) {
    return ct.Time, nil
}

// Scan retrieves CustomTime from database
func (ct *CustomTime) Scan(value interface{}) error {
    if value == nil {
        *ct = CustomTime{Time: time.Time{}}
        return nil
    }
    switch v := value.(type) {
    case time.Time:
        *ct = CustomTime{Time: v}
    case []byte:
        t, err := time.Parse(customLayout, string(v))
        if err != nil {
            return err
        }
        *ct = CustomTime{Time: t}
    case string:
        t, err := time.Parse(customLayout, v)
        if err != nil {
            return err
        }
        *ct = CustomTime{Time: t}
    default:
        return fmt.Errorf("cannot scan type %T into CustomTime", value)
    }
    return nil
}
