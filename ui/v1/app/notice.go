package app

import "time"

// noticeDuration is how long a notice stays in the player display before the
// song comes back.
const noticeDuration = 3 * time.Second

// showNotice shows a short message (a confirmation or an error) in the player
// display. The song returns after noticeDuration, on the next app tick.
func (m *Model) showNotice(text string) {
	m.mediaCenter.SetDisplay(text)
	m.noticeUntil = m.clock().Add(noticeDuration)
}

// expireNotice brings the song back once the notice has run its time.
func (m *Model) expireNotice() {
	if m.noticeUntil.IsZero() || m.clock().Before(m.noticeUntil) {
		return
	}
	m.noticeUntil = time.Time{}
	if m.songInfo.Title != "" {
		m.mediaCenter.SetDisplayFromSong(m.songInfo)
	} else {
		m.mediaCenter.ResetDisplay()
	}
}

// clock is the time source; tests set Model.now.
func (m *Model) clock() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}
