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
        var t42 int
        var t53 int = ref_get__int(i)
        t42 = t53
        var t43 bool = t42 < 3
        var t44 bool
        if t43 {
            t44 = true
        } else {
            t44 = false
        }
        if t44 {
            var t45 int
            var t52 int = ref_get__int(i)
            t45 = t52
            var t50 string = _goml_ToString_isize_to_string(t45)
            _goml_runtime_core_string_println(t50)
            var t46 int
            var t49 int = ref_get__int(i)
            t46 = t49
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
        var t22 int
        var t41 int = ref_get__int(j)
        t22 = t41
        var t23 bool = t22 < 4
        var t24 bool
        if t23 {
            var t35 int
            var t40 int = ref_get__int(j)
            t35 = t40
            var t36 bool = t35 == 1
            if t36 {
                t24 = true
            } else {
                var t37 int
                var t39 int = ref_get__int(j)
                t37 = t39
                var t38 bool = t37 != 3
                t24 = t38
            }
        } else {
            t24 = false
        }
        if t24 {
            var t25 int
            var t34 int = ref_get__int(total)
            t25 = t34
            var t26 int
            var t33 int = ref_get__int(j)
            t26 = t33
            var t27 int = t25 + t26
            ref_set__int(total, t27)
            var t28 int
            var t31 int = ref_get__int(j)
            t28 = t31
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
    var t21 *_goml_ref_int = ref__int(value)
    sum = t21
    Loop_loop2:
    for {
        var t5 int
        var t20 int = ref_get__int(k)
        t5 = t20
        var t6 bool
        switch t5 {
        case 0:
            t6 = true
        case 1:
            var t17 int
            var t19 int = ref_get__int(sum)
            t17 = t19
            var t18 bool = t17 == 0
            if t18 {
                t6 = true
            } else {
                t6 = false
            }
        case 2:
            t6 = true
        default:
            t6 = false
        }
        if t6 {
            var t7 int
            var t16 int = ref_get__int(sum)
            t7 = t16
            var t8 int
            var t15 int = ref_get__int(k)
            t8 = t15
            var t9 int = t7 + t8
            ref_set__int(sum, t9)
            var t10 int
            var t13 int = ref_get__int(k)
            t10 = t13
            var t11 int = t10 + 1
            ref_set__int(k, t11)
            continue
        } else {
            break Loop_loop2
        }
    }
    var t1 int
    var t4 int = ref_get__int(sum)
    t1 = t4
    var t2 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    var t0 *_goml_ref_int = ref__int(value)
    return t0
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    var t0 int = ref_get__int(self)
    return t0
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
    var t1 bool = t0 < 0
    if t1 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        var t5 string = "-" + t4
        return t5
    } else {
        var t6 uint64 = uint64(int64(t0))
        var t7 string = decimal_string(t6)
        return t7
    }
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
