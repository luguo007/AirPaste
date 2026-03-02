package clipboard

import "github.com/airpaste/airpaste/internal/model"

type EventEmitter interface {
	EmitItemCreated(item *model.ClipboardItem)
	EmitItemDeleted(id string)
	EmitItemExpired(id string)
}

type noopEmitter struct{}

func (n *noopEmitter) EmitItemCreated(item *model.ClipboardItem) {}

func (n *noopEmitter) EmitItemDeleted(id string) {}

func (n *noopEmitter) EmitItemExpired(id string) {}
