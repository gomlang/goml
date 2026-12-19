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

type _goml_ref_int struct {
    value int
}

func ref__int(value int) *_goml_ref_int {
    return &_goml_ref_int{
        value: value,
    }
}

func ref_get__int(reference *_goml_ref_int) int {
    return reference.value
}

func ref_set__int(reference *_goml_ref_int, value int) struct{} {
    reference.value = value
    return struct{}{}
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

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func find(wanted int) _goml_Option__isize {
    var current *_goml_ref_int
    var value_1 int = 0
    var t6 *_goml_ref_int = ref__int(value_1)
    current = t6
    for {
        var value int
        var t5 int = ref_get__int(current)
        value = t5
        var t0 bool = value >= 5
        if t0 {
            return _goml_Option__isize{
                _tag: 0,
            }
        } else {
            var t1 bool = value == wanted
            if t1 {
                var t2 _goml_Option__isize = _goml_Option__isize{
                    _p0: value,
                    _tag: 1,
                }
                return t2
            } else {
                var t3 int = value + 1
                ref_set__int(current, t3)
            }
        }
        continue
    }
}

func main0() struct{} {
    var t0 bool
    var wanted_1 int = 3
    var t7 _goml_Option__isize = find(wanted_1)
    switch t7._tag {
    case 0:
        t0 = false
    case 1:
        t0 = true
    default:
        panic("non-exhaustive match")
    }
    var t5 string = _goml_ToString_bool_to_string(t0)
    _goml_runtime_core_string_println(t5)
    var t1 bool
    var wanted int = 8
    var t4 _goml_Option__isize = find(wanted)
    switch t4._tag {
    case 0:
        t1 = false
    case 1:
        t1 = true
    default:
        panic("non-exhaustive match")
    }
    var t2 string = _goml_ToString_bool_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func main() {
    main0()
}
