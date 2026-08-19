package application

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"corridorops/internal/fault"
)

func TestConcurrentTelemetryHasSingleWinner(t *testing.T) {
	coordinator, _, sensor, now := newRuntimeCoordinator(t)
	start := make(chan struct{})
	errorsCh := make(chan error, 2)
	var wait sync.WaitGroup
	for i := 0; i < 2; i++ {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			<-start
			_, err := coordinator.RecordTelemetry(context.Background(), TelemetryInput{TenantID: "tenant-a", SensorID: sensor.ID, RequestID: fmt.Sprintf("request-race-%d", index), Value: 10, ObservedAt: now})
			errorsCh <- err
		}(i)
	}
	close(start)
	wait.Wait()
	close(errorsCh)
	success, conflict := 0, 0
	for err := range errorsCh {
		if err == nil {
			success++
		} else if fault.IsCode(err, fault.CodeConflict) {
			conflict++
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
	counts, _ := coordinator.MonitoringOverview(context.Background(), "tenant-a")
	if counts["readings"] != 1 {
		t.Fatalf("readings=%d", counts["readings"])
	}
}
