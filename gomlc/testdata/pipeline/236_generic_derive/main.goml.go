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

type _goml_NoTraits struct {
    value int
}

type _goml_Wrapper__NoTraits struct {
    value _goml_NoTraits
}

type _goml_Generic__NoTraits__NoTraits struct {
    first _goml_Wrapper__NoTraits
    second _goml_Wrapper__NoTraits
}

type _goml_Ordering uint8

type _goml_GenericChoice__NoTraits__NoTraits struct {
    _p0 _goml_Wrapper__NoTraits
    _tag uint8
}

func main0() struct{} {
    var t0 _goml_NoTraits = _goml_NoTraits{
        value: 1,
    }
    var wrapped _goml_Wrapper__NoTraits = _goml_Wrapper__NoTraits{
        value: t0,
    }
    var left _goml_Generic__NoTraits__NoTraits = _goml_Generic__NoTraits__NoTraits{
        first: wrapped,
        second: wrapped,
    }
    var right _goml_Generic__NoTraits__NoTraits = _goml_Generic__NoTraits__NoTraits{
        first: wrapped,
        second: wrapped,
    }
    var t1 string = _goml_ToString_Generic_NoTraits_NoTraits_to_string(left)
    println__T_string(t1)
    var t2 bool = _goml_PartialEq_Generic_NoTraits_NoTraits_eq(left, right)
    println__T_bool(t2)
    var t3 uint64 = _goml_Hash_Generic_NoTraits_NoTraits_hash(left)
    var t4 uint64 = _goml_Hash_Generic_NoTraits_NoTraits_hash(right)
    var t5 bool = t3 == t4
    var t33 string = _goml_ToString_bool_to_string(t5)
    _goml_runtime_core_string_println(t33)
    var empty _goml_GenericChoice__NoTraits__NoTraits = _goml_GenericChoice__NoTraits__NoTraits{
        _tag: 0,
    }
    var value _goml_GenericChoice__NoTraits__NoTraits = _goml_GenericChoice__NoTraits__NoTraits{
        _p0: wrapped,
        _tag: 1,
    }
    var t6 string = _goml_ToString_GenericChoice_NoTraits_NoTraits_to_string(empty)
    var t31 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t31)
    var t7 string = _goml_ToString_GenericChoice_NoTraits_NoTraits_to_string(value)
    var t29 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t29)
    var t8 bool = _goml_PartialEq_GenericChoice_NoTraits_NoTraits_eq(empty, value)
    var t9 bool = !t8
    var t27 string = _goml_ToString_bool_to_string(t9)
    _goml_runtime_core_string_println(t27)
    var t10 uint64
    var t21_source int = 0
    var t21 uint64 = uint64(int(t21_source))
    var t22 uint64 = t21 + 14695981039346656037
    var h_2 uint64 = t22 + 2
    var t23_source int = 0
    var t23 uint64 = uint64(int(t23_source))
    var t24 uint64 = t23 + 1099511628211
    var t25 uint64 = h_2 * t24
    var t26 uint64 = _goml_Hash_Wrapper_NoTraits_hash(wrapped)
    var h_3 uint64 = t25 + t26
    t10 = h_3
    var t11 uint64
    var t15_source int = 0
    var t15 uint64 = uint64(int(t15_source))
    var t16 uint64 = t15 + 14695981039346656037
    var h uint64 = t16 + 2
    var t17_source int = 0
    var t17 uint64 = uint64(int(t17_source))
    var t18 uint64 = t17 + 1099511628211
    var t19 uint64 = h * t18
    var t20 uint64 = _goml_Hash_Wrapper_NoTraits_hash(wrapped)
    var h_1 uint64 = t19 + t20
    t11 = h_1
    var t12 bool = t10 == t11
    var t13 string = _goml_ToString_bool_to_string(t12)
    _goml_runtime_core_string_println(t13)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_Generic_NoTraits_NoTraits_to_string(self _goml_Generic__NoTraits__NoTraits) string {
    var t0 string = "Generic { " + "first: "
    var t1 string
    t1 = "wrapped"
    var t2 string = t0 + t1
    var t3 string = t2 + ", "
    var t4 string = t3 + "second: "
    var t5 string
    t5 = "wrapped"
    var t6 string = t4 + t5
    var t7 string = t6 + " }"
    return t7
}

func println__T_bool(value bool) struct{} {
    var t0 string
    var t2 string = _goml_runtime_core_bool_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_PartialEq_Generic_NoTraits_NoTraits_eq(self _goml_Generic__NoTraits__NoTraits, other _goml_Generic__NoTraits__NoTraits) bool {
    var t0 bool
    t0 = true
    if t0 {
        return true
    } else {
        return false
    }
}

func _goml_Hash_Generic_NoTraits_NoTraits_hash(self _goml_Generic__NoTraits__NoTraits) uint64 {
    var t0_source int = 0
    var t0 uint64 = uint64(int(t0_source))
    var h uint64 = t0 + 14695981039346656037
    var t1_source int = 0
    var t1 uint64 = uint64(int(t1_source))
    var t2 uint64 = t1 + 1099511628211
    var t3 uint64 = h * t2
    var t4 uint64
    t4 = 7
    var h_1 uint64 = t3 + t4
    var t5_source int = 0
    var t5 uint64 = uint64(int(t5_source))
    var t6 uint64 = t5 + 1099511628211
    var t7 uint64 = h_1 * t6
    var t8 uint64
    t8 = 7
    var h_2 uint64 = t7 + t8
    return h_2
}

func _goml_ToString_GenericChoice_NoTraits_NoTraits_to_string(self _goml_GenericChoice__NoTraits__NoTraits) string {
    switch self._tag {
    case 0:
        return "GenericChoice::Empty"
    case 1:
        var t0 string
        t0 = "wrapped"
        var t1 string = "GenericChoice::Value(" + t0
        var t2 string = t1 + ")"
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func _goml_PartialEq_GenericChoice_NoTraits_NoTraits_eq(self _goml_GenericChoice__NoTraits__NoTraits, other _goml_GenericChoice__NoTraits__NoTraits) bool {
    switch other._tag {
    case 0:
        switch self._tag {
        case 0:
            return true
        default:
            return false
        }
    case 1:
        switch self._tag {
        case 1:
            return true
        default:
            return false
        }
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_Hash_Wrapper_NoTraits_hash(self _goml_Wrapper__NoTraits) uint64 {
    return 7
}

func main() {
    main0()
}
