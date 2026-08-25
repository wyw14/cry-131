package service

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"time"

	"icearena/internal/brine"
	"icearena/internal/chiller"
	"icearena/internal/journal"
	"icearena/internal/model"
	"icearena/internal/rink"
	"icearena/internal/sensor"
)

func (r *Runtime) Recover(ctx context.Context) error {
	replayed, err := r.Journal.Replay()
	if err != nil {
		return err
	}
	if err := r.Sessions.Recover(replayed); err != nil {
		return err
	}
	r.Alarms.Recover(replayed)
	if err := r.restoreSnapshot(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, value := range r.Sessions.List() {
		if value.Mode == model.ModeRecovering || value.Mode == model.ModeIdle {
			continue
		}
		if err := r.StartCooling(ctx, value.RinkID, value.ID); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runtime) SaveRuntime() error {
	sessions := r.Sessions.RecoverySnapshot()
	permits := r.Permits.Snapshot()
	rinks := r.Rinks.Snapshot()
	incidents := r.Alarms.Snapshot()
	brineCircuits := r.Brine.List()
	chillers, leases := r.Chillers.Snapshot()
	sensors := r.SensorState.Snapshot()
	values := map[string]any{
		"sessions":        sessions,
		"permits":         permits,
		"rinks":           rinks,
		"incidents":       incidents,
		"brine":           brineCircuits,
		"chillers":        chillers,
		"capacity_leases": leases,
		"sensors":         sensors,
		"saved_at":        time.Now().UTC(),
	}
	return r.Journal.SaveSnapshot("runtime", journal.Snapshot{Revision: uint64(time.Now().UTC().UnixNano()), Values: values})
}

func (r *Runtime) restoreSnapshot() error {
	snapshot, err := r.Journal.LoadSnapshot("runtime")
	if err != nil {
		return err
	}
	var sessions map[string]model.Session
	if err := decodeSnapshotValue(snapshot.Values["sessions"], &sessions); err != nil {
		return err
	}
	if len(sessions) > 0 {
		r.Sessions.SetRecovered(sessions)
	}
	var brineCircuits []brine.Circuit
	if err := decodeSnapshotValue(snapshot.Values["brine"], &brineCircuits); err != nil {
		return err
	}
	r.Brine.Restore(brineCircuits)
	var chillers []chiller.Unit
	if err := decodeSnapshotValue(snapshot.Values["chillers"], &chillers); err != nil {
		return err
	}
	var leases []chiller.CapacityLease
	if err := decodeSnapshotValue(snapshot.Values["capacity_leases"], &leases); err != nil {
		return err
	}
	r.Chillers.Restore(chillers, leases)
	var sensors sensor.Snapshot
	if err := decodeSnapshotValue(snapshot.Values["sensors"], &sensors); err != nil {
		return err
	}
	r.SensorState.Restore(sensors)
	active := map[string]string{}
	for rinkID, value := range r.Sessions.RecoverySnapshot() {
		active[rinkID] = value.ID
	}
	var permits []model.PermitDecision
	if err := decodeSnapshotValue(snapshot.Values["permits"], &permits); err != nil {
		return err
	}
	r.Permits.Restore(permits, active)
	var rinks []rink.Status
	if err := decodeSnapshotValue(snapshot.Values["rinks"], &rinks); err != nil {
		return err
	}
	r.Rinks.Restore(rinks, r.Sessions.RecoverySnapshot())
	var incidents []model.Incident
	if err := decodeSnapshotValue(snapshot.Values["incidents"], &incidents); err != nil {
		return err
	}
	r.Alarms.Replace(incidents)
	return nil
}

func decodeSnapshotValue(value any, target any) error {
	if value == nil {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}
