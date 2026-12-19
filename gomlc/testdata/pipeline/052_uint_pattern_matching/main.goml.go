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

type _goml_Counter struct {
    start uint32
    end uint64
}

type _goml_Ordering uint8

func is_flag8(value uint8) bool {
    switch value {
    case 0:
        return true
    case 200:
        return true
    default:
        return false
    }
}

func is_flag16(value uint16) bool {
    switch value {
    case 1024:
        return true
    case 65000:
        return true
    default:
        return false
    }
}

func is_flag32(value uint32) bool {
    switch value {
    case 4000000000:
        return true
    case 1234567890:
        return true
    default:
        return false
    }
}

func report(label string, value bool) string {
    var t0 string
    var t2 string = _goml_runtime_core_bool_to_string(value)
    t0 = t2
    var t1 string = label + t0
    return t1
}

func main0() struct{} {
    var t0 bool = is_flag8(200)
    var t1 string = report("u8_hit=", t0)
    var t2 bool = is_flag8(15)
    var t3 string = report(",u8_miss=", t2)
    var t4 string = t1 + t3
    var t5 bool = is_flag16(65000)
    var t6 string = report(",u16_hit=", t5)
    var t7 string = t4 + t6
    var t8 bool = is_flag16(42)
    var t9 string = report(",u16_miss=", t8)
    var t10 string = t7 + t9
    var t11 bool = is_flag32(1234567890)
    var t12 string = report(",u32_hit=", t11)
    var t13 string = t10 + t12
    var t14 bool
    var value_2 uint32 = 99
    switch value_2 {
    case 4000000000:
        t14 = true
    case 1234567890:
        t14 = true
    default:
        t14 = false
    }
    var t15 string
    var label_4 string = ",u32_miss="
    var t42 string = _goml_ToString_bool_to_string(t14)
    var t43 string = label_4 + t42
    t15 = t43
    var t16 string = t13 + t15
    var t17 bool
    var value_1 uint64 = 900000000
    switch value_1 {
    case 900000000:
        t17 = true
    case 600000000:
        t17 = true
    default:
        t17 = false
    }
    var t18 string
    var label_3 string = ",u64_hit="
    var t40 string = _goml_ToString_bool_to_string(t17)
    var t41 string = label_3 + t40
    t18 = t41
    var t19 string = t16 + t18
    var t20 bool
    var value uint64 = 700000000
    switch value {
    case 900000000:
        t20 = true
    case 600000000:
        t20 = true
    default:
        t20 = false
    }
    var t21 string
    var label_2 string = ",u64_miss="
    var t38 string = _goml_ToString_bool_to_string(t20)
    var t39 string = label_2 + t38
    t21 = t39
    var t22 string = t19 + t21
    var t23 bool
    var t36 uint32 = 4000000000
    var t37 uint64 = 900000000
    switch t37 {
    case 900000000:
        switch t36 {
        case 4000000000:
            t23 = true
        default:
            t23 = false
        }
    case 600000000:
        t23 = true
    default:
        t23 = false
    }
    var t24 string
    var label_1 string = ",struct_first="
    var t34 string = _goml_ToString_bool_to_string(t23)
    var t35 string = label_1 + t34
    t24 = t35
    var t25 string = t22 + t24
    var t26 bool
    var t32 uint32 = 12
    var t33 uint64 = 600000000
    switch t33 {
    case 900000000:
        switch t32 {
        case 4000000000:
            t26 = true
        default:
            t26 = false
        }
    case 600000000:
        t26 = true
    default:
        t26 = false
    }
    var t27 string
    var label string = ",struct_second="
    var t30 string = _goml_ToString_bool_to_string(t26)
    var t31 string = label + t30
    t27 = t31
    var message string = t25 + t27
    var t28 string = _goml_ToString_string_to_string(message)
    _goml_runtime_core_string_println(t28)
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
