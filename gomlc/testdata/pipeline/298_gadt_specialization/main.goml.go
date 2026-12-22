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
    var t9 int32 = 42
    t0 = accepts__T_i32(t9, tag)
    var t7 string = _goml_ToString_bool_to_string(t0)
    _goml_runtime_core_string_println(t7)
    var t1 bool
    var t4 bool = false
    var t5 _goml_Tag__bool = _goml_Tag__bool{}
    t1 = accepts__T_bool(t4, t5)
    var t2 string = _goml_ToString_bool_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
}

func accepts__T_i32(value int32, tag _goml_Tag__i32) bool {
    var t0 bool
    if value == 42 {
        t0 = true
        return t0
    } else {
        t0 = false
        return t0
    }
}

func accepts__T_bool(value bool, tag _goml_Tag__bool) bool {
    var t0 bool
    Shared_k0:
    for {
        if value {
            t0 = true
            break Shared_k0
        }
        if !value {
            t0 = false
            break Shared_k0
        }
        panic("non-exhaustive match")
    }
    return t0
}

func main() {
    main0()
}
