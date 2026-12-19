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

type _goml_S struct {}

type _goml_Ordering uint8

func _goml_A_S_foo(self _goml_S) string {
    return "A"
}

func _goml_C_S_bar(self _goml_S) string {
    return "C"
}

func main0() struct{} {
    var s _goml_S = _goml_S{}
    var t0 string
    var t8 string = _goml_A_S_foo(s)
    t0 = t8
    var t6 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t6)
    var t2 string
    var t5 string = _goml_C_S_bar(s)
    t2 = t5
    var t3 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t3)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
