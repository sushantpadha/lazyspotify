package app

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/core/history"
	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/utils"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
)

func newHistory() *history.Tracker {
	cfg := utils.GetConfig().History
	tr, err := history.New(cfg.Enabled, cfg.MaxEntries, time.Now)
	if err != nil {
		logger.Log.Warn().Err(err).Msg("loading play history failed; starting empty")
	}
	return tr
}

// playRecorded refreshes the Recent panel after a play was recorded.
func (m *Model) playRecorded(_ history.Entry, ok bool) tea.Cmd {
	if !ok {
		return nil
	}
	return m.mediaCenter.RefreshRecent()
}

// handleGetRecent serves both Recent views from the local history, as one page.
func (m *Model) handleGetRecent(request common.MediaRequest) tea.Cmd {
	entities := recentEntities(m.history, request.Kind)
	pagination := common.PaginationInfo{CurrentPage: 1, TotalPages: 1, TotalItems: len(entities)}
	return func() tea.Msg {
		return mediaLoadedMsg{entities: entities, kind: common.Recent, pagination: pagination, request: request}
	}
}

func recentEntities(tr *history.Tracker, kind common.MediaRequestKind) []common.Entity {
	now := tr.Now()
	if kind == common.GetRecentContexts {
		return common.MapSlice(tr.Contexts(), func(c history.Context) common.Entity {
			return common.Entity{
				Name:        c.Name,
				Desc:        history.RelativeTime(c.PlayedAt, now),
				ID:          c.LastTrackURI,
				ContextURI:  c.URI,
				ContextName: c.Name,
			}
		})
	}
	return common.MapSlice(tr.Tracks(), func(e history.Entry) common.Entity {
		name := e.Name
		if len(e.Artists) > 0 {
			name += " — " + strings.Join(e.Artists, ", ")
		}
		// The time leads the second line: a narrow panel truncates the first.
		desc := history.RelativeTime(e.PlayedAt, now)
		if e.ContextName != "" {
			desc += " · " + e.ContextName
		}
		return common.Entity{
			Name:        name,
			Desc:        desc,
			ID:          e.URI,
			ContextURI:  e.ContextURI,
			ContextName: e.ContextName,
		}
	})
}
