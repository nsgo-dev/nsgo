package driver

import (
	"slices"
	"sync"
	"testing"
)

func TestServiceBridgeHandoff(t *testing.T) {
	for _, tc := range []struct {
		name      string
		push      func([]byte)
		set       func(func([]byte))
		connected func() bool
	}{
		{"CloudStorageReports", ReportCloudStorage, HearCloudStorage, nil},
		{"GameServicesReports", ReportGameServices, HearGameServices, nil},
		{"GameServicesCommands", SendGameServices, ConnectGameServices, GameServicesConnected},
		{"RecordingCommands", SendRecording, ConnectRecordings, RecordingsConnected},
		{"RecordingReports", ReportRecording, HearRecordings, nil},
		{"LiveUpdateCommands", SendLiveUpdate, ConnectLiveUpdates, nil},
		{"LiveUpdateReports", ReportLiveUpdate, HearLiveUpdates, nil},
		{"AttestCommands", SendAttest, ConnectAttest, AttestConnected},
		{"AttestReports", ReportAttest, HearAttest, nil},
		{"VoiceCommands", SendVoice, ConnectVoice, VoiceConnected},
		{"VoiceReports", ReportVoice, HearVoice, nil},
		{"DataSyncReports", ReportDataSync, HearDataSync, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("Concurrent", func(t *testing.T) {
				t.Cleanup(func() { tc.set(nil) })
				tc.push([]byte("A"))
				tc.push([]byte("B"))
				entered, resume := make(chan struct{}), make(chan struct{})
				done := make(chan []string)
				go func() {
					var got []string
					tc.set(func(msg []byte) {
						if string(msg) == "A" {
							entered <- struct{}{}
							<-resume
						}
						// Record completion so an overlapping C would precede A.
						got = append(got, string(msg))
					})
					done <- got
				}()
				<-entered
				if tc.connected != nil && !tc.connected() {
					t.Error("not connected during delivery")
				}
				tc.push([]byte("C"))
				resume <- struct{}{}
				if got := <-done; !slices.Equal(got, []string{"A", "B", "C"}) {
					t.Errorf("delivered %v, want A B C", got)
				}
			})

			t.Run("Replace", func(t *testing.T) {
				t.Cleanup(func() { tc.set(nil) })
				tc.push([]byte("A"))
				tc.push([]byte("B"))
				var got []string
				tc.set(func(msg []byte) {
					got = append(got, "old:"+string(msg))
					if string(msg) == "A" {
						tc.push([]byte("C"))
						tc.set(func(msg []byte) { got = append(got, "new:"+string(msg)) })
						got = append(got, "returned")
					}
				})
				if !slices.Equal(got, []string{"old:A", "returned", "new:B", "new:C"}) {
					t.Errorf("replacement did not take over after A: %v", got)
				}
			})

			t.Run("Disconnect", func(t *testing.T) {
				t.Cleanup(func() { tc.set(nil) })
				tc.push([]byte("A"))
				tc.push([]byte("B"))
				var got []string
				tc.set(func(msg []byte) {
					got = append(got, "old:"+string(msg))
					tc.set(nil)
				})
				if tc.connected != nil && tc.connected() {
					t.Error("still connected after disconnect")
				}
				tc.push([]byte("C"))
				tc.set(func(msg []byte) { got = append(got, "new:"+string(msg)) })
				if !slices.Equal(got, []string{"old:A", "new:B", "new:C"}) {
					t.Errorf("reconnected with wrong backlog: %v", got)
				}
			})
		})
	}
}

func TestAttestDisconnectDuringLiveCommand(t *testing.T) {
	t.Cleanup(func() { ConnectAttest(nil) })
	var got []string
	ConnectAttest(func(msg []byte) {
		got = append(got, "old:"+string(msg))
		if string(msg) == "A" {
			SendAttest([]byte("B"))
			ConnectAttest(nil)
		}
	})
	SetAttestAvailable(true)
	SendAttest([]byte("A"))
	if AttestAvailable() || AttestConnected() {
		t.Error("attestation remained available or connected after disconnect")
	}
	ConnectAttest(func(msg []byte) { got = append(got, "new:"+string(msg)) })
	if !slices.Equal(got, []string{"old:A", "new:B"}) {
		t.Errorf("reconnected with wrong commands: %v", got)
	}
}

func TestDataSyncDisconnectDuringReport(t *testing.T) {
	t.Cleanup(func() {
		HearDataSync(nil)
		ConnectDataSync(nil)
	})
	ReportDataSync([]byte("stale"))
	ConnectDataSync(nil) // No listener yet: discard reports from the previous host.
	ConnectDataSync(func(msg []byte) error {
		ReportDataSync(msg)
		return nil
	})
	if err := SendDataSync([]byte("A")); err != nil {
		t.Fatal(err)
	}
	ReportDataSync([]byte("B"))
	var got []string
	HearDataSync(func(msg []byte) {
		if msg == nil {
			got = append(got, "disconnect")
			return
		}
		if string(msg) == "A" {
			ReportDataSync(nil) // Only a host disconnect can send a nil report.
			ConnectDataSync(nil)
			if DataSyncConnected() {
				t.Error("host still connected after disconnect")
			}
		}
		got = append(got, string(msg))
	})
	if !slices.Equal(got, []string{"A", "B", "disconnect"}) {
		t.Errorf("reports across host disconnect = %v, want A B disconnect", got)
	}
}

func TestBridgeQueuePanicRecovery(t *testing.T) {
	var q bridgeQueue
	q.push([]byte("A"))
	q.push([]byte("B"))

	var got []string
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		q.set(func(msg []byte) {
			got = append(got, string(msg))
			if string(msg) == "A" {
				panic("boom")
			}
		})
	}()
	if recovered != "boom" {
		t.Fatalf("recover = %v, want boom", recovered)
	}

	// The queue must not stay wedged in draining state, and any leftover backlog
	// must still be delivered ahead of newly pushed messages.
	q.push([]byte("C"))
	if !slices.Equal(got, []string{"A", "B", "C"}) {
		t.Errorf("delivered after panic = %v, want A B C", got)
	}
}

func TestDataSyncReconnectWaitsForDisconnect(t *testing.T) {
	t.Cleanup(func() {
		HearDataSync(nil)
		ConnectDataSync(nil)
	})
	entered, release := make(chan struct{}, 1), make(chan struct{}, 1)
	var mu sync.Mutex
	var events []string
	record := func(e string) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
	}
	HearDataSync(func(msg []byte) {
		if msg == nil {
			record("disconnect")
			return
		}
		record(string(msg))
		if string(msg) == "old-report" {
			entered <- struct{}{}
			<-release
		}
	})
	ConnectDataSync(func([]byte) error { return nil })

	reportDone := make(chan struct{}, 1)
	go func() {
		ReportDataSync([]byte("old-report"))
		reportDone <- struct{}{}
	}()
	<-entered

	// Disconnect while the old host's report is still draining, then reconnect
	// from another goroutine: reconnect must not complete before the queued nil
	// disconnect has been delivered to the listener.
	ConnectDataSync(nil)
	reconnected := make(chan struct{}, 1)
	go func() {
		ConnectDataSync(func([]byte) error { return nil })
		record("reconnected")
		reconnected <- struct{}{}
	}()

	release <- struct{}{}
	<-reportDone
	<-reconnected

	if !slices.Equal(events, []string{"old-report", "disconnect", "reconnected"}) {
		t.Fatalf("events = %v, want [old-report disconnect reconnected]", events)
	}
	if !DataSyncConnected() {
		t.Fatal("host not connected after reconnect")
	}
}
