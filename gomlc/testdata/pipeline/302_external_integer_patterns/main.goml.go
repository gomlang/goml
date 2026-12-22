package main

import (
    _goml_import_time "time"
)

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

type _goml_m_Option____go_l_time_r__t_Duration interface {
    is_goml_m_Option____go_l_time_r__t_Duration()
}

type _goml_None struct {}

func (_ _goml_None) is_goml_m_Option____go_l_time_r__t_Duration() {}

type _goml_Some struct {
    _0 _goml_import_time.Duration
}

func (_ _goml_Some) is_goml_m_Option____go_l_time_r__t_Duration() {}

const (
    _goml_Second _goml_import_time.Duration = _goml_import_time.Second
    _goml_Millisecond _goml_import_time.Duration = _goml_import_time.Millisecond
)

func pair(value _goml_m_Option____go_l_time_r__t_Duration, flag bool) string {
    switch matched := value.(type) {
    case _goml_None:
        return "d"
    case _goml_Some:
        var t0 _goml_import_time.Duration = matched._0
        if flag {
            if t0 == _goml_Second {
                return "a"
            }
            if t0 == _goml_Millisecond {
                return "b"
            } else {
                return "c"
            }
        } else {
            if t0 == _goml_Millisecond {
                return "b"
            } else {
                return "e"
            }
        }
    default:
        panic("non-exhaustive match")
    }
}

func literal(value _goml_import_time.Duration) string {
    switch value {
    case 0:
        return "zero"
    case -5:
        return "minus"
    default:
        if value >= 1 && value <= 9 {
            return "few"
        }
        if value == _goml_Second {
            return "second"
        }
        if value == 1000000 {
            return "million"
        } else {
            return "other"
        }
    }
}

func main0() struct{} {
    var t0 string = literal(0)
    println__T_string(t0)
    var t1 string = literal(-5)
    println__T_string(t1)
    var t2 string = literal(4)
    var t37 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t37)
    var t3 string = literal(_goml_Second)
    var t35 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t35)
    var t4 string = literal(_goml_Millisecond)
    var t33 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t33)
    var t5 string = literal(77)
    var t31 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t31)
    var t6 string
    if _goml_Second == _goml_Second {
        t6 = "second"
    } else {
        if _goml_Second == _goml_Millisecond {
            t6 = "ms"
        } else {
            t6 = "other"
        }
    }
    var t27 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t27)
    var t7 string
    if _goml_Millisecond == _goml_Second {
        t7 = "second"
    } else {
        if _goml_Millisecond == _goml_Millisecond {
            t7 = "ms"
        } else {
            t7 = "other"
        }
    }
    var t23 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t23)
    var t8 _goml_m_Option____go_l_time_r__t_Duration = _goml_Some{
        _0: _goml_Second,
    }
    var t9 string = pair(t8, true)
    var t21 string = _goml_ToString_string_to_string(t9)
    _goml_runtime_core_string_println(t21)
    var t10 _goml_m_Option____go_l_time_r__t_Duration = _goml_Some{
        _0: _goml_Second,
    }
    var t11 string = pair(t10, false)
    var t19 string = _goml_ToString_string_to_string(t11)
    _goml_runtime_core_string_println(t19)
    var t12 _goml_m_Option____go_l_time_r__t_Duration = _goml_Some{
        _0: _goml_Millisecond,
    }
    var t13 string = pair(t12, true)
    var t17 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t17)
    var t14 string = pair(_goml_None{}, true)
    var t15 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t15)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
