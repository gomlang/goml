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

type _goml_Tuple2_bool_bool struct {
    _0 bool
    _1 bool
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

func test_nested_match(x _goml_Tuple2_bool_bool, y _goml_Tuple2_bool_bool) struct{} {
    var t0 bool = x._0
    var t1 bool = x._1
    switch t1 {
    case true:
        var t2 bool = y._0
        var t3 bool = y._1
        switch t3 {
        case true:
            switch t2 {
            case true:
                var value string = "case4"
                var t4 string = _goml_ToString_string_to_string(value)
                _goml_runtime_core_string_println(t4)
                return struct{}{}
            case false:
                var value_1 string = "case3"
                var t6 string = _goml_ToString_string_to_string(value_1)
                _goml_runtime_core_string_println(t6)
                return struct{}{}
            default:
                panic("non-exhaustive match")
            }
        case false:
            var value_2 string = "case4"
            var t8 string = _goml_ToString_string_to_string(value_2)
            _goml_runtime_core_string_println(t8)
            return struct{}{}
        default:
            panic("non-exhaustive match")
        }
    case false:
        switch t0 {
        case true:
            var t10 bool = y._0
            var t11 bool = y._1
            switch t11 {
            case true:
                switch t10 {
                case true:
                    var value_3 string = "case2"
                    var t12 string = _goml_ToString_string_to_string(value_3)
                    _goml_runtime_core_string_println(t12)
                    return struct{}{}
                case false:
                    var value_4 string = "case1"
                    var t14 string = _goml_ToString_string_to_string(value_4)
                    _goml_runtime_core_string_println(t14)
                    return struct{}{}
                default:
                    panic("non-exhaustive match")
                }
            case false:
                var value_5 string = "case2"
                var t16 string = _goml_ToString_string_to_string(value_5)
                _goml_runtime_core_string_println(t16)
                return struct{}{}
            default:
                panic("non-exhaustive match")
            }
        case false:
            var t18 bool = y._0
            var t19 bool = y._1
            switch t19 {
            case true:
                switch t18 {
                case true:
                    var value_6 string = "case4"
                    var t20 string = _goml_ToString_string_to_string(value_6)
                    _goml_runtime_core_string_println(t20)
                    return struct{}{}
                case false:
                    var value_7 string = "case3"
                    var t22 string = _goml_ToString_string_to_string(value_7)
                    _goml_runtime_core_string_println(t22)
                    return struct{}{}
                default:
                    panic("non-exhaustive match")
                }
            case false:
                var value_8 string = "case4"
                var t24 string = _goml_ToString_string_to_string(value_8)
                _goml_runtime_core_string_println(t24)
                return struct{}{}
            default:
                panic("non-exhaustive match")
            }
        default:
            panic("non-exhaustive match")
        }
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 _goml_Tuple2_bool_bool = _goml_Tuple2_bool_bool{
        _0: true,
        _1: false,
    }
    var t1 _goml_Tuple2_bool_bool = _goml_Tuple2_bool_bool{
        _0: false,
        _1: true,
    }
    test_nested_match(t0, t1)
    var t3 _goml_Tuple2_bool_bool = _goml_Tuple2_bool_bool{
        _0: true,
        _1: false,
    }
    var t4 _goml_Tuple2_bool_bool = _goml_Tuple2_bool_bool{
        _0: true,
        _1: false,
    }
    test_nested_match(t3, t4)
    var t6 _goml_Tuple2_bool_bool = _goml_Tuple2_bool_bool{
        _0: false,
        _1: true,
    }
    var t7 _goml_Tuple2_bool_bool = _goml_Tuple2_bool_bool{
        _0: false,
        _1: true,
    }
    test_nested_match(t6, t7)
    var t9 _goml_Tuple2_bool_bool = _goml_Tuple2_bool_bool{
        _0: false,
        _1: true,
    }
    var t10 _goml_Tuple2_bool_bool = _goml_Tuple2_bool_bool{
        _0: true,
        _1: false,
    }
    test_nested_match(t9, t10)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
