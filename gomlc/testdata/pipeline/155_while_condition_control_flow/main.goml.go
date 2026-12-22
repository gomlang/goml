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
    Loop_loop0:
    for {
        var t42 int = ref_get__int(i)
        var t43 bool = t42 < 3
        var t44 bool
        if t43 {
            t44 = true
        } else {
            t44 = false
        }
        if t44 {
            var t45 int = ref_get__int(i)
            var t50 string = _goml_ToString_isize_to_string(t45)
            _goml_runtime_core_string_println(t50)
            var t46 int = ref_get__int(i)
            var t47 int = t46 + 1
            ref_set__int(i, t47)
            continue
        } else {
            break Loop_loop0
        }
    }
    var j *_goml_ref_int = _goml_Ref_isize_new(0)
    var total *_goml_ref_int = _goml_Ref_isize_new(0)
    Loop_loop1:
    for {
        var t22 int = ref_get__int(j)
        var t23 bool = t22 < 4
        var t24 bool
        if t23 {
            var t35 int = ref_get__int(j)
            if t35 == 1 {
                t24 = true
            } else {
                var t37 int = ref_get__int(j)
                t24 = t37 != 3
            }
        } else {
            t24 = false
        }
        if t24 {
            var t25 int = ref_get__int(total)
            var t26 int = ref_get__int(j)
            var t27 int = t25 + t26
            ref_set__int(total, t27)
            var t28 int = ref_get__int(j)
            var t29 int = t28 + 1
            ref_set__int(j, t29)
            continue
        } else {
            break Loop_loop1
        }
    }
    var t0 int = _goml_Ref_isize_get(total)
    println__T_isize(t0)
    var k *_goml_ref_int = _goml_Ref_isize_new(0)
    var sum *_goml_ref_int
    var value int = 0
    sum = ref__int(value)
    Loop_loop2:
    for {
        var t5 int = ref_get__int(k)
        var t6 bool
        switch t5 {
        case 0, 2:
            t6 = true
        case 1:
            var t17 int = ref_get__int(sum)
            if t17 == 0 {
                t6 = true
            } else {
                t6 = false
            }
        default:
            t6 = false
        }
        if t6 {
            var t7 int = ref_get__int(sum)
            var t8 int = ref_get__int(k)
            var t9 int = t7 + t8
            ref_set__int(sum, t9)
            var t10 int = ref_get__int(k)
            var t11 int = t10 + 1
            ref_set__int(k, t11)
            continue
        } else {
            break Loop_loop2
        }
    }
    var t1 int = ref_get__int(sum)
    var t2 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    return ref__int(value)
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    return ref_get__int(self)
}

func println__T_isize(value int) struct{} {
    var t0 string = __goml_builtin_int_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
    if t0 < 0 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        return "-" + t4
    } else {
        var t6 uint64 = uint64(int64(t0))
        return decimal_string(t6)
    }
}

func signed_decimal_string(value int64) string {
    if value < 0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        return "-" + t3
    } else {
        var t5 uint64 = uint64(int64(value))
        return decimal_string(t5)
    }
}

func decimal_string(value uint64) string {
    if value == 0 {
        return "0"
    }
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    for remaining > 0 {
        var t17 uint64 = remaining % 10
        var t18 uint8 = uint8(uint64(t17))
        var t19 uint8 = t18 + 48
        vec_push__uint8(reversed, t19)
        var compound_old_1 uint64 = remaining
        var compound_value_1 uint64 = 10
        remaining = compound_old_1 / compound_value_1
    }
    var t1 int = vec_len__uint8(reversed)
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int = vec_len__uint8(reversed)
        if offset < t4 {
            var t6 int = vec_len__uint8(reversed)
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            offset = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    return t2._1
}

func main() {
    main0()
}
