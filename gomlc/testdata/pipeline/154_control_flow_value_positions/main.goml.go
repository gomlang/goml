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
    var i *_goml_ref_int
    var value_3 int = 0
    var t39 *_goml_ref_int = ref__int(value_3)
    i = t39
    var sum *_goml_ref_int
    var value_2 int = 0
    var t38 *_goml_ref_int = ref__int(value_2)
    sum = t38
    Loop_loop0:
    for {
        var t22 int
        var t37 int = ref_get__int(i)
        t22 = t37
        var t23 bool = t22 < 5
        if t23 {
            var t24 int
            var t36 int = ref_get__int(i)
            t24 = t36
            var t25 int = t24 + 1
            ref_set__int(i, t25)
            var t26 int
            var t34 int = ref_get__int(i)
            t26 = t34
            var t27 bool = t26 == 3
            var t28 int
            Shared_k1:
            for {
                if t27 {
                    continue Loop_loop0
                } else {
                    var t33 int = ref_get__int(i)
                    t28 = t33
                    break Shared_k1
                }
            }
            var t29 int
            var t32 int = ref_get__int(sum)
            t29 = t32
            var t30 int = t29 + t28
            ref_set__int(sum, t30)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t21 int = ref_get__int(sum)
    t0 = t21
    var t19 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t19)
    var j *_goml_ref_int
    var value_1 int = 0
    var t18 *_goml_ref_int = ref__int(value_1)
    j = t18
    var total *_goml_ref_int
    var value int = 0
    var t17 *_goml_ref_int = ref__int(value)
    total = t17
    Loop_loop1:
    for {
        var t5 int
        var t16 int = ref_get__int(j)
        t5 = t16
        var t6 int = t5 + 1
        ref_set__int(j, t6)
        var t7 int
        var t14 int = ref_get__int(j)
        t7 = t14
        var t8 int
        Shared_k0:
        for {
            switch t7 {
            case 5:
                break Loop_loop1
            default:
                var t13 int = ref_get__int(j)
                t8 = t13
                break Shared_k0
            }
        }
        var t9 int
        var t12 int = ref_get__int(total)
        t9 = t12
        var t10 int = t9 + t8
        ref_set__int(total, t10)
        continue
    }
    var t1 int
    var t4 int = ref_get__int(total)
    t1 = t4
    var t2 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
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
