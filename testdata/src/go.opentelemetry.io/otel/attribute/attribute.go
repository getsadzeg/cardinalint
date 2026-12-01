// Package attribute is a minimal stub of go.opentelemetry.io/otel/attribute
// for analysistest. Signatures follow opentelemetry-go v1.47.0
// (attribute/kv.go, key.go, set.go).
package attribute

type Key string

type Value struct{ s string }

type KeyValue struct {
	Key   Key
	Value Value
}

type Set struct{ kvs []KeyValue }

func String(k, v string) KeyValue { return KeyValue{Key: Key(k), Value: Value{s: v}} }

func Int(k string, v int) KeyValue { return KeyValue{Key: Key(k)} }

func Bool(k string, v bool) KeyValue { return KeyValue{Key: Key(k)} }

func (k Key) String(v string) KeyValue { return KeyValue{Key: k, Value: Value{s: v}} }

func StringValue(v string) Value { return Value{s: v} }

func NewSet(kvs ...KeyValue) Set { return Set{kvs: kvs} }
