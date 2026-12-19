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

type _goml_Task struct {
    _p0 int32
    _p1 bool
    _tag uint8
}

type _goml_Tag__i32 struct{}

type _goml_Tag__bool struct{}

func main0() struct{} {
    var tag _goml_Tag__i32 = _goml_Tag__i32{}
    var t0 bool
    var value_1 int32 = 42
    var t7 bool = accepts__T_i32(value_1, tag)
    t0 = t7
    var t5 string = _goml_ToString_bool_to_string(t0)
    _goml_runtime_core_string_println(t5)
    var t1 bool
    var value bool = false
    var tag_1 _goml_Tag__bool = _goml_Tag__bool{}
    var t4 bool = accepts__T_bool(value, tag_1)
    t1 = t4
    var t2 string = _goml_ToString_bool_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func accepts__T_i32(value int32, tag _goml_Tag__i32) bool {
    var t0 bool = value == 42
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = false
    }
    return t1
}

func accepts__T_bool(value bool, tag _goml_Tag__bool) bool {
    var t0 bool = value == true
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t2 bool = value == false
        if t2 {
            t1 = false
        } else {
            var t3 bool = missing__bool("")
            t1 = t3
        }
    }
    return t1
}

func main() {
    main0()
}
