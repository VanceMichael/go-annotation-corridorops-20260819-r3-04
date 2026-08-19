package store

import (
	"database/sql"
	"fmt"
)

type telemetryInsertOutcome struct {
	rows int64
	err  error
}

func inspectTelemetryInsert(result sql.Result) telemetryInsertOutcome {
	if result == nil {
		return telemetryInsertOutcome{err: fmt.Errorf("missing insert result")}
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return telemetryInsertOutcome{err: err}
	}
	return telemetryInsertOutcome{rows: rows}
}

func (outcome telemetryInsertOutcome) validate() error {
	if outcome.err != nil {
		return outcome.err
	}
	if outcome.rows == 0 {
		return monitoringConflict("insert sensor reading", nil)
	}
	if outcome.rows > 1 {
		return fmt.Errorf("insert sensor reading changed %d rows", outcome.rows)
	}
	return nil
}

func requireSingleTelemetryInsert(result sql.Result) error {
	outcome := inspectTelemetryInsert(result)
	if err := outcome.validate(); err != nil {
		return err
	}
	return nil
}
