package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_uint8 struct {
    items []uint8
}

func vec_with_capacity__uint8(capacity int) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: make([]uint8, 0, capacity),
    }
}

func vec_push__uint8(vec *_goml_vec_uint8, elem uint8) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__uint8(vec *_goml_vec_uint8, index int) uint8 {
    return vec.items[index]
}

func vec_len__uint8(vec *_goml_vec_uint8) int {
    return int(len(vec.items))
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

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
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
    var i *_goml_ref_int = _goml_Ref_isize_new(0)
    var total *_goml_ref_int = _goml_Ref_isize_new(0)
    Loop_loop0:
    for {
        var t24 int
        var t45 int = ref_get__int(i)
        t24 = t45
        var t25 bool = t24 == 0
        var t26 bool
        if t25 {
            var value_5 int = 1
            ref_set__int(i, value_5)
            t26 = true
        } else {
            var t42 int
            var t44 int = ref_get__int(i)
            t42 = t44
            var t43 bool = t42 < 4
            if t43 {
                t26 = true
            } else {
                t26 = false
            }
        }
        if t26 {
            var t27 int
            var t40 int = ref_get__int(total)
            t27 = t40
            var t28 int
            var t39 int = ref_get__int(i)
            t28 = t39
            var t29 int = t27 + t28
            ref_set__int(total, t29)
            var t30 int
            var t37 int = ref_get__int(i)
            t30 = t37
            var t31 bool = t30 == 1
            Shared_k3:
            for {
                if t31 {
                    var value_4 int = 2
                    ref_set__int(i, value_4)
                    continue Loop_loop0
                } else {
                    break Shared_k3
                }
            }
            var t32 int
            var t35 int = ref_get__int(i)
            t32 = t35
            var t33 int = t32 + 1
            ref_set__int(i, t33)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t23 int = ref_get__int(total)
    t0 = t23
    var t21 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t21)
    var j *_goml_ref_int
    var value_3 int = 0
    var t20 *_goml_ref_int = ref__int(value_3)
    j = t20
    var total2 *_goml_ref_int
    var value_2 int = 0
    var t19 *_goml_ref_int = ref__int(value_2)
    total2 = t19
    Loop_loop1:
    for {
        var t5 int
        var t18 int = ref_get__int(j)
        t5 = t18
        var t6 bool
        switch t5 {
        case 0:
            var value int = 1
            ref_set__int(j, value)
            t6 = true
        case 1:
            var value_1 int = 2
            ref_set__int(j, value_1)
            t6 = true
        case 2:
            t6 = true
        default:
            t6 = false
        }
        if t6 {
            var t7 int
            var t15 int = ref_get__int(total2)
            t7 = t15
            var t8 int
            var t14 int = ref_get__int(j)
            t8 = t14
            var t9 int = t7 + t8
            ref_set__int(total2, t9)
            var t10 int
            var t12 int = ref_get__int(j)
            t10 = t12
            var t11 bool = t10 == 2
            Shared_k1:
            for {
                if t11 {
                    break Loop_loop1
                } else {
                    break Shared_k1
                }
            }
            continue
        } else {
            break Loop_loop1
        }
    }
    var t1 int
    var t4 int = ref_get__int(total2)
    t1 = t4
    var t2 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    var t0 *_goml_ref_int = ref__int(value)
    return t0
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func signed_decimal_string(value int64) string {
    var t0 bool = value < 0
    if t0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        var t4 string = "-" + t3
        return t4
    } else {
        var t5 uint64 = uint64(int64(value))
        var t6 string = decimal_string(t5)
        return t6
    }
}

func decimal_string(value uint64) string {
    var t0 bool = value == 0
    if t0 {
        return "0"
    } else {}
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    Loop_loop0:
    for {
        var t16 bool = remaining > 0
        if t16 {
            var t17 uint64 = remaining % 10
            var t18 uint8 = uint8(uint64(t17))
            var t19 uint8 = t18 + 48
            vec_push__uint8(reversed, t19)
            var compound_old_1 uint64 = remaining
            var compound_value_1 uint64 = 10
            var t20 uint64 = compound_old_1 / compound_value_1
            remaining = t20
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 int
    var t15 int = vec_len__uint8(reversed)
    t1 = t15
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int
        var t14 int = vec_len__uint8(reversed)
        t4 = t14
        var t5 bool = offset < t4
        if t5 {
            var t6 int
            var t13 int = vec_len__uint8(reversed)
            t6 = t13
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            var t10 int = compound_old + compound_value
            offset = t10
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t3 string = t2._1
    return t3
}

func main() {
    main0()
}
