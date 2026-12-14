package admit

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os/exec"
	"time"
)

// statusTimeout bounds one `robosled status --json` or `robosled cancel`. A
// variable so tests can shorten it.
var statusTimeout = 5 * time.Second

// ticket is one entry of robosled's queue: State is waiting, stalled or dead.
type ticket struct{ ID, Label, State string }

type status struct {
	Mem *struct {
		AdmitsMiB *int64 `json:"admits_mib"`
	} `json:"mem"`
	Tickets []ticket `json:"tickets"`
}

// readStatus runs `robosled status --json` in the pool's environment, within
// statusTimeout.
func readStatus(ctx context.Context, robosled string) (status, error) {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, robosled, "status", "--json").Output()
	var st status
	if err == nil {
		err = json.Unmarshal(out, &st)
	}
	return st, err
}

// AdmitsMiB is the need a new request would be admitted with now:
// mem.admits_mib.
func AdmitsMiB(ctx context.Context, robosled string) (int64, error) {
	st, err := readStatus(ctx, robosled)
	switch {
	case err != nil:
		return 0, err
	case st.Mem == nil || st.Mem.AdmitsMiB == nil:
		return 0, errors.New("robosled's status has no mem.admits_mib")
	}
	return *st.Mem.AdmitsMiB, nil
}

// sweep cancels, once each, the waiting tickets of the gate's label. Each
// cancelled request of a previous pool ends 75, which wakes nothing here.
func (g *Gate) sweep(ctx context.Context) {
	st, err := readStatus(ctx, g.cfg.Robosled)
	if err != nil {
		g.log.Warn("reading robosled's queue for a previous pool's requests", slog.String("error", err.Error()))
		return
	}
	for _, t := range st.Tickets {
		if t.Label != g.cfg.Label || t.State != "waiting" {
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, statusTimeout)
		err := exec.CommandContext(cctx, g.cfg.Robosled, "cancel", t.ID).Run()
		cancel()
		g.log.Info("cancelled a previous pool's robosled request", slog.String("ticket", t.ID), slog.Any("error", err))
	}
}
