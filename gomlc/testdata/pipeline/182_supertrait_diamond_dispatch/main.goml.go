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

type _goml_Value struct {}

type _goml_Ordering uint8

func _goml_Base_Value_base(self _goml_Value) string {
    return "B"
}

func _goml_Left_Value_left(self _goml_Value) string {
    return "L"
}

func _goml_Right_Value_right(self _goml_Value) string {
    return "R"
}

func _goml_Diamond_Value_diamond(self _goml_Value) string {
    return "D"
}

func main0() struct{} {
    var t0 _goml_Value = _goml_Value{}
    var t1 string
    var t4 string = _goml_Base_Value_base(t0)
    var t5 string = _goml_Left_Value_left(t0)
    var t6 string = t4 + t5
    var t7 string = _goml_Right_Value_right(t0)
    var t8 string = t6 + t7
    var t9 string = _goml_Diamond_Value_diamond(t0)
    var t10 string = t8 + t9
    t1 = t10
    var t2 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
