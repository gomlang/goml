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

func test_int_comparisons() struct{} {
    var a int32 = 10
    var b int32 = 20
    var c int32 = 10
    var less bool = a < b
    var t0 string = _goml_ToString_bool_to_string(less)
    var t1 string = "10 < 20: " + t0
    var t56 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t56)
    var greater bool = b > a
    var t3 string
    var t55 string = _goml_runtime_core_bool_to_string(greater)
    t3 = t55
    var t4 string = "20 > 10: " + t3
    var t53 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t53)
    var less_eq1 bool = a <= b
    var t6 string
    var t52 string = _goml_runtime_core_bool_to_string(less_eq1)
    t6 = t52
    var t7 string = "10 <= 20: " + t6
    var t50 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t50)
    var less_eq2 bool = a <= c
    var t9 string
    var t49 string = _goml_runtime_core_bool_to_string(less_eq2)
    t9 = t49
    var t10 string = "10 <= 10: " + t9
    var t47 string = _goml_ToString_string_to_string(t10)
    _goml_runtime_core_string_println(t47)
    var greater_eq1 bool = b >= a
    var t12 string
    var t46 string = _goml_runtime_core_bool_to_string(greater_eq1)
    t12 = t46
    var t13 string = "20 >= 10: " + t12
    var t44 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t44)
    var greater_eq2 bool = c >= a
    var t15 string
    var t43 string = _goml_runtime_core_bool_to_string(greater_eq2)
    t15 = t43
    var t16 string = "10 >= 10: " + t15
    var t41 string = _goml_ToString_string_to_string(t16)
    _goml_runtime_core_string_println(t41)
    var eq1 bool = a == c
    var t18 string
    var t40 string = _goml_runtime_core_bool_to_string(eq1)
    t18 = t40
    var t19 string = "10 == 10: " + t18
    var t38 string = _goml_ToString_string_to_string(t19)
    _goml_runtime_core_string_println(t38)
    var eq2 bool = a == b
    var t21 string
    var t37 string = _goml_runtime_core_bool_to_string(eq2)
    t21 = t37
    var t22 string = "10 == 20: " + t21
    var t35 string = _goml_ToString_string_to_string(t22)
    _goml_runtime_core_string_println(t35)
    var neq1 bool = a != b
    var t24 string
    var t34 string = _goml_runtime_core_bool_to_string(neq1)
    t24 = t34
    var t25 string = "10 != 20: " + t24
    var t32 string = _goml_ToString_string_to_string(t25)
    _goml_runtime_core_string_println(t32)
    var neq2 bool = a != c
    var t27 string
    var t31 string = _goml_runtime_core_bool_to_string(neq2)
    t27 = t31
    var t28 string = "10 != 10: " + t27
    var t29 string = _goml_ToString_string_to_string(t28)
    _goml_runtime_core_string_println(t29)
    return struct{}{}
}

func test_float_comparisons() struct{} {
    var x float64 = 3.14
    var y float64 = 2.71
    var z float64 = 3.14
    var less bool = y < x
    var t0 string = _goml_ToString_bool_to_string(less)
    var t1 string = "2.71 < 3.14: " + t0
    var t56 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t56)
    var greater bool = x > y
    var t3 string
    var t55 string = _goml_runtime_core_bool_to_string(greater)
    t3 = t55
    var t4 string = "3.14 > 2.71: " + t3
    var t53 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t53)
    var less_eq1 bool = y <= x
    var t6 string
    var t52 string = _goml_runtime_core_bool_to_string(less_eq1)
    t6 = t52
    var t7 string = "2.71 <= 3.14: " + t6
    var t50 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t50)
    var less_eq2 bool = x <= z
    var t9 string
    var t49 string = _goml_runtime_core_bool_to_string(less_eq2)
    t9 = t49
    var t10 string = "3.14 <= 3.14: " + t9
    var t47 string = _goml_ToString_string_to_string(t10)
    _goml_runtime_core_string_println(t47)
    var greater_eq1 bool = x >= y
    var t12 string
    var t46 string = _goml_runtime_core_bool_to_string(greater_eq1)
    t12 = t46
    var t13 string = "3.14 >= 2.71: " + t12
    var t44 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t44)
    var greater_eq2 bool = z >= x
    var t15 string
    var t43 string = _goml_runtime_core_bool_to_string(greater_eq2)
    t15 = t43
    var t16 string = "3.14 >= 3.14: " + t15
    var t41 string = _goml_ToString_string_to_string(t16)
    _goml_runtime_core_string_println(t41)
    var eq1 bool = x == z
    var t18 string
    var t40 string = _goml_runtime_core_bool_to_string(eq1)
    t18 = t40
    var t19 string = "3.14 == 3.14: " + t18
    var t38 string = _goml_ToString_string_to_string(t19)
    _goml_runtime_core_string_println(t38)
    var eq2 bool = x == y
    var t21 string
    var t37 string = _goml_runtime_core_bool_to_string(eq2)
    t21 = t37
    var t22 string = "3.14 == 2.71: " + t21
    var t35 string = _goml_ToString_string_to_string(t22)
    _goml_runtime_core_string_println(t35)
    var neq1 bool = x != y
    var t24 string
    var t34 string = _goml_runtime_core_bool_to_string(neq1)
    t24 = t34
    var t25 string = "3.14 != 2.71: " + t24
    var t32 string = _goml_ToString_string_to_string(t25)
    _goml_runtime_core_string_println(t32)
    var neq2 bool = x != z
    var t27 string
    var t31 string = _goml_runtime_core_bool_to_string(neq2)
    t27 = t31
    var t28 string = "3.14 != 3.14: " + t27
    var t29 string = _goml_ToString_string_to_string(t28)
    _goml_runtime_core_string_println(t29)
    return struct{}{}
}

func main0() struct{} {
    var value_2 string = "=== Integer Comparisons ==="
    var t9 string = _goml_ToString_string_to_string(value_2)
    _goml_runtime_core_string_println(t9)
    test_int_comparisons()
    var value_1 string = ""
    var t7 string = _goml_ToString_string_to_string(value_1)
    _goml_runtime_core_string_println(t7)
    var value string = "=== Float Comparisons ==="
    var t5 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t5)
    test_float_comparisons()
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
