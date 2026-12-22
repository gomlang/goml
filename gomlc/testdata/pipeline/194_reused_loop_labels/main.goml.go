package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_ref_bool struct {
    value bool
}

func ref__bool(value bool) *_goml_ref_bool {
    return &_goml_ref_bool{
        value: value,
    }
}

func ref_get__bool(reference *_goml_ref_bool) bool {
    return reference.value
}

func ref_set__bool(reference *_goml_ref_bool, value bool) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_FloatNatural struct {
    words *_goml_vec_uint32
}

type _goml_ParsedFloat struct {
    valid bool
    negative bool
    special int
    numerator _goml_FloatNatural
    decimal_exponent int
    binary_exponent int
    hexadecimal bool
    significant_digits int
}

type _goml_Ordering uint8

type _goml_Event uint8

const (
    _goml_Open _goml_Event = 0
    _goml_Close _goml_Event = 1
    _goml_Advance _goml_Event = 2
    _goml_Error _goml_Event = 3
)

func main0() struct{} {
    var running *_goml_ref_bool
    var value_4 bool = true
    running = ref__bool(value_4)
    for ref_get__bool(running) {
        var event _goml_Event = _goml_Open
        switch event {
        case _goml_Open:
            var scanning_1 *_goml_ref_bool
            var value_3 bool = false
            scanning_1 = ref__bool(value_3)
            for ref_get__bool(scanning_1) {}
        case _goml_Close, _goml_Advance, _goml_Error:
        default:
            panic("non-exhaustive match")
        }
        var scanning *_goml_ref_bool
        var value_2 bool = false
        scanning = ref__bool(value_2)
        for ref_get__bool(scanning) {}
        var value_1 bool = false
        ref_set__bool(running, value_1)
    }
    var value string = "ok"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
