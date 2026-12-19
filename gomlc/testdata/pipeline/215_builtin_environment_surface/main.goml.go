package main

import (
    _goml_os "os"
    _goml_reflect "reflect"
)

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
}

func _goml_runtime_core_string_byte_slice(s string, start int, end int) string {
    return s[start:end]
}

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

type _goml_vec_int32 struct {
    items []int32
}

func vec_new__int32() *_goml_vec_int32 {
    return &_goml_vec_int32{
        items: nil,
    }
}

func vec_push__int32(vec *_goml_vec_int32, elem int32) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_set__int32(vec *_goml_vec_int32, index int, value int32) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__int32(vec *_goml_vec_int32) int {
    return int(len(vec.items))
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

type _goml_ref_int32 struct {
    value int32
}

func ref__int32(value int32) *_goml_ref_int32 {
    return &_goml_ref_int32{
        value: value,
    }
}

func ref_get__int32(reference *_goml_ref_int32) int32 {
    return reference.value
}

func ref_set__int32(reference *_goml_ref_int32, value int32) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__int32(a *_goml_ref_int32, b *_goml_ref_int32) bool {
    return a == b
}

func ptr_hash__int32(reference *_goml_ref_int32) uint64 {
    return uint64(_goml_reflect.ValueOf(reference).Pointer())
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

type _goml_Tuple2_int32_bool struct {
    _0 int32
    _1 bool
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

type _goml_FnIterator__isize struct {
    next_fn func() _goml_Option__isize
}

type closure_env_main_0 struct {}

type closure_env_goml_builtin_range_0 struct {
    current *_goml_ref_int
    end int
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func main0() struct{} {
    var native int = 7
    var small int8 = 8
    var unsigned uint8 = 9
    var t0 string
    var t38 string = __goml_builtin_int_to_string(native)
    t0 = t38
    var t1 string
    var t37 string = __goml_builtin_int8_to_string(small)
    t1 = t37
    var t2 string = t0 + t1
    var t3 string
    var t36 string = __goml_builtin_uint8_to_string(unsigned)
    t3 = t36
    var t4 string = t2 + t3
    var t5 string
    var value_1 string = "abcd"
    var start_1 int = 1
    var end_1 int = 3
    var t31 bool = string_is_char_boundary(value_1, start_1)
    var t32 bool
    if t31 {
        var t35 bool = string_is_char_boundary(value_1, end_1)
        t32 = t35
    } else {
        t32 = false
    }
    if t32 {
        var t33 string = _goml_runtime_core_string_byte_slice(value_1, start_1, end_1)
        t5 = t33
        var text string = t4 + t5
        var value *_goml_ref_int32 = ref__int32(1)
        ref_set__int32(value, 2)
        var same bool = ptr_eq__int32(value, value)
        ptr_hash__int32(value)
        var values *_goml_vec_int32 = vec_new__int32()
        var t7 int32 = ref_get__int32(value)
        vec_push__int32(values, t7)
        vec_push__int32(values, 3)
        vec_set__int32(values, 1, 4)
        var t8 int = vec_len__int32(values)
        var values_slice []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
            var view []int32 = p0.items[p1:p2]
            if p2 > len(p0.items) {
                panic("slice bounds out of range")
            }
            return view
        }(values, 0, t8)
        var t9 int = len(values_slice)
        var nested []int32 = func(p0 []int32, p1 int, p2 int) []int32 {
            var view []int32 = p0[p1:p2]
            if p2 > len(p0) {
                panic("slice bounds out of range")
            }
            return view
        }(values_slice, 0, t9)
        var channel chan int32 = func(p0 int) chan int32 {
            return make(chan int32, p0)
        }(1)
        var t10 int32 = nested[1]
        func(p0 chan int32, p1 int32) struct{} {
            p0 <- p1
            return struct{}{}
        }(channel, t10)
        var received _goml_Tuple2_int32_bool = func(p0 chan int32) _goml_Tuple2_int32_bool {
            var value int32
            var ok bool
            value, ok = <-p0
            return _goml_Tuple2_int32_bool{
                _0: value,
                _1: ok,
            }
        }(channel)
        func(p0 chan int32) struct{} {
            close(p0)
            return struct{}{}
        }(channel)
        var t11 _goml_FnIterator__isize
        var start int = 0
        var end int = 3
        var t30 _goml_FnIterator__isize = __goml_builtin_range(start, end)
        t11 = t30
        var t12 closure_env_main_0 = closure_env_main_0{}
        var t13 func(int, int) int = func(p0 int, p1 int) int {
            return closure_main_0_apply(t12, p0, p1)
        }
        var total int = std_iter_fold_A_isize_I_FnIterator_isize_T_isize(t11, 0, t13)
        var t14 string
        var t29 string = _goml_runtime_core_bool_to_string(same)
        t14 = t29
        var t15 string = text + t14
        var t16 int32 = received._0
        var t17 string
        var t28 string = __goml_builtin_int32_to_string(t16)
        t17 = t28
        var t18 string = t15 + t17
        var t19 bool = received._1
        var t20 string
        var t27 string = _goml_runtime_core_bool_to_string(t19)
        t20 = t27
        var t21 string = t18 + t20
        var t22 string
        var t26 string = __goml_builtin_int_to_string(total)
        t22 = t26
        var t23 string = t21 + t22
        var t24 string = _goml_ToString_string_to_string(t23)
        _goml_runtime_core_string_println(t24)
        return struct{}{}
    } else {
        var t34 string = _goml_runtime_core_string_byte_slice(value_1, -1, -1)
        t5 = t34
        var text string = t4 + t5
        var value *_goml_ref_int32 = ref__int32(1)
        ref_set__int32(value, 2)
        var same bool = ptr_eq__int32(value, value)
        ptr_hash__int32(value)
        var values *_goml_vec_int32 = vec_new__int32()
        var t7 int32 = ref_get__int32(value)
        vec_push__int32(values, t7)
        vec_push__int32(values, 3)
        vec_set__int32(values, 1, 4)
        var t8 int = vec_len__int32(values)
        var values_slice []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
            var view []int32 = p0.items[p1:p2]
            if p2 > len(p0.items) {
                panic("slice bounds out of range")
            }
            return view
        }(values, 0, t8)
        var t9 int = len(values_slice)
        var nested []int32 = func(p0 []int32, p1 int, p2 int) []int32 {
            var view []int32 = p0[p1:p2]
            if p2 > len(p0) {
                panic("slice bounds out of range")
            }
            return view
        }(values_slice, 0, t9)
        var channel chan int32 = func(p0 int) chan int32 {
            return make(chan int32, p0)
        }(1)
        var t10 int32 = nested[1]
        func(p0 chan int32, p1 int32) struct{} {
            p0 <- p1
            return struct{}{}
        }(channel, t10)
        var received _goml_Tuple2_int32_bool = func(p0 chan int32) _goml_Tuple2_int32_bool {
            var value int32
            var ok bool
            value, ok = <-p0
            return _goml_Tuple2_int32_bool{
                _0: value,
                _1: ok,
            }
        }(channel)
        func(p0 chan int32) struct{} {
            close(p0)
            return struct{}{}
        }(channel)
        var t11 _goml_FnIterator__isize
        var start int = 0
        var end int = 3
        var t30 _goml_FnIterator__isize = __goml_builtin_range(start, end)
        t11 = t30
        var t12 closure_env_main_0 = closure_env_main_0{}
        var t13 func(int, int) int = func(p0 int, p1 int) int {
            return closure_main_0_apply(t12, p0, p1)
        }
        var total int = std_iter_fold_A_isize_I_FnIterator_isize_T_isize(t11, 0, t13)
        var t14 string
        var t29 string = _goml_runtime_core_bool_to_string(same)
        t14 = t29
        var t15 string = text + t14
        var t16 int32 = received._0
        var t17 string
        var t28 string = __goml_builtin_int32_to_string(t16)
        t17 = t28
        var t18 string = t15 + t17
        var t19 bool = received._1
        var t20 string
        var t27 string = _goml_runtime_core_bool_to_string(t19)
        t20 = t27
        var t21 string = t18 + t20
        var t22 string
        var t26 string = __goml_builtin_int_to_string(total)
        t22 = t26
        var t23 string = t21 + t22
        var t24 string = _goml_ToString_string_to_string(t23)
        _goml_runtime_core_string_println(t24)
        return struct{}{}
    }
}

func std_iter_fold_A_isize_I_FnIterator_isize_T_isize(iterator _goml_FnIterator__isize, initial int, combine func(int, int) int) int {
    var accumulator int = initial
    Loop_loop0:
    for {
        var t0 _goml_Option__isize
        var t3 func() _goml_Option__isize = iterator.next_fn
        var t4 _goml_Option__isize = t3()
        t0 = t4
        switch t0._tag {
        case 1:
            var t1 int = t0._p0
            var t2 int = combine(accumulator, t1)
            accumulator = t2
            continue
        default:
            break Loop_loop0
        }
    }
    return accumulator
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

func __goml_builtin_int8_to_string(value int8) string {
    var t0 int64 = int64(int8(value))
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

func __goml_builtin_uint8_to_string(value uint8) string {
    var t0 uint64 = uint64(uint8(value))
    var t1 string = decimal_string(t0)
    return t1
}

func string_is_char_boundary(value string, index int) bool {
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t9 int
        var t11 int = _goml_runtime_core_string_len(value)
        t9 = t11
        var t10 bool = index > t9
        t1 = t10
    }
    if t1 {
        return false
    } else {
        var t2 int
        var t8 int = _goml_runtime_core_string_len(value)
        t2 = t8
        var t3 bool = index == t2
        if t3 {
            return true
        } else {
            var t4 uint8
            var t7 uint8 = _goml_runtime_core_string_byte_get(value, index)
            t4 = t7
            var t5 uint8 = t4 & 192
            var t6 bool = t5 != 128
            return t6
        }
    }
}

func __goml_builtin_range(start int, end int) _goml_FnIterator__isize {
    var current *_goml_ref_int = ref__int(start)
    var t0 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: end,
    }
    var t1 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t0)
    }
    var t2 _goml_FnIterator__isize = _goml_FnIterator__isize{
        next_fn: t1,
    }
    return t2
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int32_to_string(value int32) string {
    var t0 int64 = int64(int32(value))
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

func closure_main_0_apply(env closure_env_main_0, sum int, item int) int {
    var t0 int = sum + item
    return t0
}

func closure_goml_builtin_range_0_apply(env closure_env_goml_builtin_range_0) _goml_Option__isize {
    var current *_goml_ref_int = env.current
    var end int = env.end
    var value int = ref_get__int(current)
    var t0 bool = value < end
    if t0 {
        var t1 int = value + 1
        ref_set__int(current, t1)
        var t2 _goml_Option__isize = _goml_Option__isize{
            _p0: value,
            _tag: 1,
        }
        return t2
    } else {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
}

func main() {
    main0()
}
