package models

import "errors"

// ErrNoRecord returns an error if the record isn't found in the table.
var ErrNoRecord = errors.New("models: no matching record found")
