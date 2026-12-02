package server

import "lrcsnc/internal/pkg/event"

var lastEventTypes []event.EventType = []event.EventType{
	event.EventTypePlayerChanged,
	event.EventTypeRateChanged,
	event.EventTypeSongChanged,
	event.EventTypePlaybackStatusChanged,
	event.EventTypeLyricsDataChanged,
	event.EventTypeActiveLineChanged,
	event.EventTypeActiveWordChanged,
	event.EventTypeOverwriteRequired,
}

func makeDefaultLastEvents() []event.Event {
	events := make([]event.Event, 8)

	for i, et := range lastEventTypes {
		events[i] = event.MakeDefaultEvent(et)
	}

	return events
}
