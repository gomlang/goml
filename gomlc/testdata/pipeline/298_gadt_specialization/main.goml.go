package main

import (
    _goml_os "os"
)

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

func _goml_intrinsic_missing(s string) struct{} {
    println("missing: " + s)
    panic("")
    return struct{}{}
}

type _goml_vec_uint32 struct {
    items []uint32
}

func missing__bool(s string) bool {
    _goml_intrinsic_missing(s)
    var ret bool
    return ret
}

type FloatNatural struct {
    words *_goml_vec_uint32
}

type ParsedFloat struct {
    valid bool
    negative bool
    special int
    numerator FloatNatural
    decimal_exponent int
    binary_exponent int
    hexadecimal bool
    significant_digits int
}

type Ordering uint8

type Task struct {
    _p0 int32
    _p1 bool
    _tag uint8
}

type Tag__i32 struct{}

type Tag__bool struct{}

func main0() struct{} {
    var tag__0 Tag__i32 = Tag__i32{}
    var t0 bool
    var inline7 int32 = 42
    var inline8 bool = accepts__T_i32(inline7, tag__0)
    t0 = inline8
    var inline5 string = _goml_m_trait__impl_i_ToString_i_bool_i_to__string(t0)
    _goml_runtime_core_string_println(inline5)
    var t1 bool
    var inline2 bool = false
    var inline3 Tag__bool = Tag__bool{}
    var inline4 bool = accepts__T_bool(inline2, inline3)
    t1 = inline4
    var inline0 string = _goml_m_trait__impl_i_ToString_i_bool_i_to__string(t1)
    _goml_runtime_core_string_println(inline0)
    return struct{}{}
}

func _goml_m_trait__impl_i_ToString_i_bool_i_to__string(self__0 bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self__0)
    return t0
}

func accepts__T_i32(value__0 int32, tag__0 Tag__i32) bool {
    var t0 bool = value__0 == 42
    var jp0 bool
    if t0 {
        jp0 = true
    } else {
        jp0 = false
    }
    return jp0
}

func accepts__T_bool(value__0 bool, tag__0 Tag__bool) bool {
    var t0 bool = value__0 == true
    var jp0 bool
    if t0 {
        jp0 = true
    } else {
        var t1 bool = value__0 == false
        if t1 {
            jp0 = false
        } else {
            var t2 bool = missing__bool("")
            jp0 = t2
        }
    }
    return jp0
}

func main() {
    main0()
}
