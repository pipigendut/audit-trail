package diff

import (
	"encoding/json"
	"reflect"

	"github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/event"
)

type Engine struct{}

func NewEngine() *Engine { return &Engine{} }

func Diff(before, after any) (event.ChangeSet, error) {
	return NewEngine().Diff(before, after)
}

func (e *Engine) Diff(before, after any) (event.ChangeSet, error) {
	bMap, err := toMap(before)
	if err != nil {
		return nil, err
	}
	aMap, err := toMap(after)
	if err != nil {
		return nil, err
	}

	changes := make(event.ChangeSet)
	for key, newVal := range aMap {
		oldVal := bMap[key]
		if !reflect.DeepEqual(oldVal, newVal) {
			changes[key] = event.FieldChange{From: oldVal, To: newVal}
		}
	}
	for key, oldVal := range bMap {
		if _, exists := aMap[key]; !exists {
			changes[key] = event.FieldChange{From: oldVal, To: nil}
		}
	}
	return changes, nil
}

func ExcludeFields(changes event.ChangeSet, fields ...string) event.ChangeSet {
	skip := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		skip[f] = struct{}{}
	}
	result := make(event.ChangeSet, len(changes))
	for k, v := range changes {
		if _, ok := skip[k]; !ok {
			result[k] = v
		}
	}
	return result
}

func toMap(v any) (map[string]any, error) {
	if v == nil {
		return map[string]any{}, nil
	}
	if m, ok := v.(map[string]any); ok {
		return m, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}
