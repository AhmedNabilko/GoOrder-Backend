package events

var Publish func(event *Event)

func Init(publish func(event *Event)) {
	Publish = publish
}
