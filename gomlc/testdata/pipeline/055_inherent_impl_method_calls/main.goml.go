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

type _goml_Shape struct {}

type _goml_Ordering uint8

func _goml_Shape_name(self _goml_Shape) string {
    return "Shape"
}

func _goml_Shape_rename(self _goml_Shape, suffix string) string {
    var t0 string
    t0 = "Shape"
    var t1 string = t0 + suffix
    return t1
}

func _goml_Shape_join(self _goml_Shape, left string, right string) string {
    var t0 string
    t0 = "Shape"
    var t1 string = left + t0
    var t2 string = t1 + right
    return t2
}

func main0() struct{} {
    var shape _goml_Shape = _goml_Shape{}
    var base string = _goml_Shape_name(shape)
    var with_suffix string = _goml_Shape_rename(shape, "!")
    var combined string = _goml_Shape_join(shape, base, with_suffix)
    println__T_string(combined)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func main() {
    main0()
}
