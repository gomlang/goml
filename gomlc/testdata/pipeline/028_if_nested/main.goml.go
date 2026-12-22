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

func classify(x int32) string {
    if x < 0 {
        return "negative"
    }
    if 0 < x {
        return "positive"
    } else {
        return "zero"
    }
}

func main0() struct{} {
    var first string = classify(-42)
    var second string = classify(0)
    var third string = classify(17)
    var shape1 string
    var a_2 int32 = 1
    var b_2 int32 = 2
    var c_2 int32 = 3
    if a_2 < b_2 {
        if b_2 < c_2 {
            shape1 = "ascending"
        } else {
            shape1 = "peak"
        }
    } else {
        if a_2 < c_2 {
            shape1 = "valley"
        } else {
            shape1 = "flat"
        }
    }
    var shape2 string
    var a_1 int32 = 3
    var b_1 int32 = 2
    var c_1 int32 = 1
    if a_1 < b_1 {
        if b_1 < c_1 {
            shape2 = "ascending"
        } else {
            shape2 = "peak"
        }
    } else {
        if a_1 < c_1 {
            shape2 = "valley"
        } else {
            shape2 = "flat"
        }
    }
    var shape3 string
    var a int32 = 2
    var b int32 = 3
    var c int32 = 2
    if a < b {
        if b < c {
            shape3 = "ascending"
        } else {
            shape3 = "peak"
        }
    } else {
        if a < c {
            shape3 = "valley"
        } else {
            shape3 = "flat"
        }
    }
    var t15 string = _goml_ToString_string_to_string(first)
    _goml_runtime_core_string_println(t15)
    var t13 string = _goml_ToString_string_to_string(second)
    _goml_runtime_core_string_println(t13)
    var t11 string = _goml_ToString_string_to_string(third)
    _goml_runtime_core_string_println(t11)
    var t9 string = _goml_ToString_string_to_string(shape1)
    _goml_runtime_core_string_println(t9)
    var t7 string = _goml_ToString_string_to_string(shape2)
    _goml_runtime_core_string_println(t7)
    var t5 string = _goml_ToString_string_to_string(shape3)
    _goml_runtime_core_string_println(t5)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
