package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_get(s string, i int) rune {
    return rune(s[i])
}

func _goml_runtime_core_char_to_string(x rune) string {
    return string(x)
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

func main0() struct{} {
    var c rune = 65
    var t0 string = char_to_string_1(c)
    var t4 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t4)
    var d rune = 98
    var t1 string
    switch d {
    case 97:
        t1 = "A"
    case 98:
        t1 = "B"
    default:
        t1 = "?"
    }
    var t2 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func char_to_string_1(value rune) string {
    var t0 uint32 = uint32(rune(value))
    var t1 bool
    if t0 <= 1114111 {
        var t5 bool = t0 >= 55296
        var t6 bool
        if t5 {
            t6 = t0 <= 57343
        } else {
            t6 = false
        }
        t1 = !t6
    } else {
        t1 = false
    }
    if t1 {
        return _goml_runtime_core_char_to_string(value)
    } else {
        _goml_runtime_core_string_get("", -1)
        return ""
    }
}

func main() {
    main0()
}
