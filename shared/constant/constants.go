// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package constant

import (
	shimjson "github.com/bem-team/bem-go-sdk/internal/encoding/json"
)

type Constant[T any] interface {
	Default() T
}

// ValueOf gives the default value of a constant from its type. It's helpful when
// constructing constants as variants in a one-of. Note that empty structs are
// marshalled by default. Usage: constant.ValueOf[constant.Foo]()
func ValueOf[T Constant[T]]() T {
	var t T
	return t.Default()
}

type Analyze string        // Always "analyze"
type Classify string       // Always "classify"
type Enrich string         // Always "enrich"
type Evaluation string     // Always "evaluation"
type Extract string        // Always "extract"
type Join string           // Always "join"
type Parse string          // Always "parse"
type PayloadShaping string // Always "payload_shaping"
type ReadMemory string     // Always "read_memory"
type Render string         // Always "render"
type Send string           // Always "send"
type Split string          // Always "split"
type Transform string      // Always "transform"
type WriteMemory string    // Always "write_memory"

func (c Analyze) Default() Analyze               { return "analyze" }
func (c Classify) Default() Classify             { return "classify" }
func (c Enrich) Default() Enrich                 { return "enrich" }
func (c Evaluation) Default() Evaluation         { return "evaluation" }
func (c Extract) Default() Extract               { return "extract" }
func (c Join) Default() Join                     { return "join" }
func (c Parse) Default() Parse                   { return "parse" }
func (c PayloadShaping) Default() PayloadShaping { return "payload_shaping" }
func (c ReadMemory) Default() ReadMemory         { return "read_memory" }
func (c Render) Default() Render                 { return "render" }
func (c Send) Default() Send                     { return "send" }
func (c Split) Default() Split                   { return "split" }
func (c Transform) Default() Transform           { return "transform" }
func (c WriteMemory) Default() WriteMemory       { return "write_memory" }

func (c Analyze) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c Classify) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c Enrich) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c Evaluation) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c Extract) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c Join) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c Parse) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c PayloadShaping) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c ReadMemory) MarshalJSON() ([]byte, error)     { return marshalString(c) }
func (c Render) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c Send) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c Split) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c Transform) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c WriteMemory) MarshalJSON() ([]byte, error)    { return marshalString(c) }

type constant[T any] interface {
	Constant[T]
	*T
}

func marshalString[T ~string, PT constant[T]](v T) ([]byte, error) {
	var zero T
	if v == zero {
		v = PT(&v).Default()
	}
	return shimjson.Marshal(string(v))
}
