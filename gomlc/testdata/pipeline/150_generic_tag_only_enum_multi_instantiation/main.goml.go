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

type _goml_Ordering uint8

type _goml_Light__i32 uint8

const (
    _goml_Light__i32_Red _goml_Light__i32 = 0
    _goml_Light__i32_Green _goml_Light__i32 = 1
)

type _goml_Light__string uint8

const (
    _goml_Light__string_Red _goml_Light__string = 0
    _goml_Light__string_Green _goml_Light__string = 1
)

func main0() struct{} {
    var t0 _goml_Light__i32
    t0 = _goml_Light__i32_Green
    var t1 string
    switch t0 {
    case _goml_Light__i32_Red:
        t1 = "ri"
    case _goml_Light__i32_Green:
        t1 = "gi"
    default:
        panic("non-exhaustive match")
    }
    var t6 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t6)
    var t2 _goml_Light__string
    t2 = _goml_Light__string_Red
    var t3 string
    switch t2 {
    case _goml_Light__string_Red:
        t3 = "rs"
    case _goml_Light__string_Green:
        t3 = "gs"
    default:
        panic("non-exhaustive match")
    }
    var t4 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t4)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
