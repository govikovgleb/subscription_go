package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

type Subscription struct {
	ID          string      `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ServiceName string      `json:"service_name" gorm:"not null"`
	Price       int         `json:"price" gorm:"not null"`
	UserID      string      `json:"user_id" gorm:"type:uuid;not null"`
	StartDate   CustomDate  `json:"start_date" gorm:"not null"`
	EndDate     *CustomDate `json:"end_date"`
}

type CustomDate struct {
	time.Time
}

const mmYYYYLayout = "01-2006"

func (d CustomDate) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + d.Format(mmYYYYLayout) + `"`), nil
}

func (d *CustomDate) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	s := strings.Trim(string(data), `"`)
	t, err := time.Parse(mmYYYYLayout, s)
	if err != nil {
		return fmt.Errorf("invalid date format, expected MM-YYYY: %w", err)
	}
	d.Time = t
	return nil
}

func (d CustomDate) Value() (driver.Value, error) {
	if d.IsZero() {
		return nil, nil
	}
	return d.Time, nil
}

func (d *CustomDate) Scan(src interface{}) error {
	if src == nil {
		return nil
	}
	switch v := src.(type) {
	case time.Time:
		d.Time = v
		return nil
	case []byte:
		t, err := time.Parse("2006-01-02", string(v))
		if err != nil {
			return err
		}
		d.Time = t
		return nil
	case string:
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return err
		}
		d.Time = t
		return nil
	default:
		return fmt.Errorf("cannot scan %T into CustomDate", src)
	}
}

func ParseMMYYYY(mmYYYY string) (CustomDate, error) {
	var cd CustomDate
	err := cd.UnmarshalJSON([]byte(`"` + mmYYYY + `"`))
	return cd, err
}
