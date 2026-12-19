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

func array_get__2_AlwaysDifferent(arr [2]_goml_AlwaysDifferent, index int) _goml_AlwaysDifferent {
    return arr[index]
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

type _goml_AlwaysDifferent struct {
    value int32
}

type _goml_Ordering uint8

func main0() struct{} {
    var t0 bool
    t0 = false
    var t24 string = _goml_ToString_bool_to_string(t0)
    _goml_runtime_core_string_println(t24)
    var t1 bool
    t1 = false
    var t2 bool = !t1
    var t22 string = _goml_ToString_bool_to_string(t2)
    _goml_runtime_core_string_println(t22)
    var t3 bool
    t3 = false
    var t4 bool
    if t3 {
        var t19 int = 2
        var t20 int = 2
        var t21 bool = t19 == t20
        t4 = t21
    } else {
        t4 = false
    }
    var t17 string = _goml_ToString_bool_to_string(t4)
    _goml_runtime_core_string_println(t17)
    var t5 _goml_AlwaysDifferent = _goml_AlwaysDifferent{
        value: 1,
    }
    var t6 _goml_AlwaysDifferent = _goml_AlwaysDifferent{
        value: 2,
    }
    var left_array [2]_goml_AlwaysDifferent = [2]_goml_AlwaysDifferent{t5, t6}
    var t7 _goml_AlwaysDifferent = _goml_AlwaysDifferent{
        value: 1,
    }
    var t8 _goml_AlwaysDifferent = _goml_AlwaysDifferent{
        value: 2,
    }
    var right_array [2]_goml_AlwaysDifferent = [2]_goml_AlwaysDifferent{t7, t8}
    array_get__2_AlwaysDifferent(left_array, 0)
    array_get__2_AlwaysDifferent(right_array, 0)
    var t11 bool
    t11 = false
    var t12 bool
    if t11 {
        array_get__2_AlwaysDifferent(left_array, 1)
        array_get__2_AlwaysDifferent(right_array, 1)
        t12 = false
    } else {
        t12 = false
    }
    var t13 string = _goml_ToString_bool_to_string(t12)
    _goml_runtime_core_string_println(t13)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func main() {
    main0()
}
