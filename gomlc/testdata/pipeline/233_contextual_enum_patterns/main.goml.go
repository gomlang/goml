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

type _goml_vec_Boxed__isize struct {
    items []_goml_Boxed__isize
}

func vec_get__Boxed__isize(vec *_goml_vec_Boxed__isize, index int) _goml_Boxed__isize {
    return vec.items[index]
}

func vec_len__Boxed__isize(vec *_goml_vec_Boxed__isize) int {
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

type _goml_ref_Option__isize struct {
    value _goml_Option__isize
}

func ref__Option__isize(value _goml_Option__isize) *_goml_ref_Option__isize {
    return &_goml_ref_Option__isize{
        value: value,
    }
}

func ref_get__Option__isize(reference *_goml_ref_Option__isize) _goml_Option__isize {
    return reference.value
}

func ref_set__Option__isize(reference *_goml_ref_Option__isize, value _goml_Option__isize) struct{} {
    reference.value = value
    return struct{}{}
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

type _goml_Second struct {
    _p0 int
    _tag uint8
}

type _goml_First__isize interface {
    isFirst__isize()
}

type _goml_First__isize_Shared struct {
    _0 int
}

func (_ _goml_First__isize_Shared) isFirst__isize() {}

type _goml_Idle struct {}

func (_ _goml_Idle) isFirst__isize() {}

type _goml_Data struct {
    _0 int
    _1 string
}

func (_ _goml_Data) isFirst__isize() {}

type _goml_Result__isize__string struct {
    _p1 string
    _p0 int
    _tag uint8
}

type _goml_Option__Result__isize__string struct {
    _p0 _goml_Result__isize__string
    _tag uint8
}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Boxed__isize struct {
    _p0 int
    _tag uint8
}

func classify(value _goml_First__isize) string {
    switch matched := value.(type) {
    case _goml_First__isize_Shared:
        var t0 int = matched._0
        var t1 string = __goml_builtin_int_to_string(t0)
        return "shared:" + t1
    case _goml_Idle:
        return "idle"
    case _goml_Data:
        var t4 int = matched._0
        var t5 string = matched._1
        var t6 string = t5 + ":"
        var t7 string = __goml_builtin_int_to_string(t4)
        return t6 + t7
    default:
        panic("non-exhaustive match")
    }
}

func nested(value _goml_Option__Result__isize__string) string {
    switch value._tag {
    case 0:
        return "none"
    case 1:
        var t0 _goml_Result__isize__string = value._p0
        switch t0._tag {
        case 0:
            var t1 int = t0._p0
            var t2 string = __goml_builtin_int_to_string(t1)
            return "ok:" + t2
        case 1:
            var t5 string = t0._p1
            return "err:" + t5
        default:
            panic("non-exhaustive match")
        }
    default:
        panic("non-exhaustive match")
    }
}

func take_once(value _goml_Option__isize) int {
    var current *_goml_ref_Option__isize = ref__Option__isize(value)
    var result *_goml_ref_int
    var value_1 int = 0
    result = ref__int(value_1)
    Loop_loop0:
    for {
        var t1 _goml_Option__isize = ref_get__Option__isize(current)
        if t1._tag == 1 {
            var t2 int = t1._p0
            ref_set__int(result, t2)
            ref_set__Option__isize(current, _goml_Option__isize{
                _tag: 0,
            })
            continue
        } else {
            break Loop_loop0
        }
    }
    return ref_get__int(result)
}

func sum_boxed(values *_goml_vec_Boxed__isize) int {
    var result *_goml_ref_int
    var value int = 0
    result = ref__int(value)
    var for_limit int = vec_len__Boxed__isize(values)
    var for_index int = 0
    for for_index < for_limit {
        var for_item _goml_Boxed__isize = vec_get__Boxed__isize(values, for_index)
        for_index = for_index + 1
        switch for_item._tag {
        case 0:
            var t3 int = for_item._p0
            var t4 int = ref_get__int(result)
            var t5 int = t4 + t3
            ref_set__int(result, t5)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return ref_get__int(result)
}

func main0() struct{} {
    var t0 _goml_Boxed__isize = _goml_Boxed__isize{
        _p0: 19,
        _tag: 0,
    }
    var t1 _goml_Boxed__isize = _goml_Boxed__isize{
        _p0: 23,
        _tag: 0,
    }
    var t2 [2]_goml_Boxed__isize = [2]_goml_Boxed__isize{t0, t1}
    var boxed *_goml_vec_Boxed__isize = func(values [2]_goml_Boxed__isize) *_goml_vec_Boxed__isize {
        var storage struct {
            vector _goml_vec_Boxed__isize
            values [2]_goml_Boxed__isize
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t2)
    var t3 _goml_First__isize = _goml_First__isize_Shared{
        _0: 7,
    }
    var t4 string = classify(t3)
    println__T_string(t4)
    var t5 string = classify(_goml_Idle{})
    println__T_string(t5)
    var t6 _goml_First__isize = _goml_Data{
        _0: 9,
        _1: "data",
    }
    var t7 string = classify(t6)
    println__T_string(t7)
    var t8 _goml_Result__isize__string = _goml_Result__isize__string{
        _p0: 11,
        _tag: 0,
    }
    var t9 _goml_Option__Result__isize__string = _goml_Option__Result__isize__string{
        _p0: t8,
        _tag: 1,
    }
    var t10 string = nested(t9)
    println__T_string(t10)
    var t11 _goml_Result__isize__string = _goml_Result__isize__string{
        _p1: "bad",
        _tag: 1,
    }
    var t12 _goml_Option__Result__isize__string = _goml_Option__Result__isize__string{
        _p0: t11,
        _tag: 1,
    }
    var t13 string = nested(t12)
    var t41 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t41)
    var t14 string = nested(_goml_Option__Result__isize__string{
        _tag: 0,
    })
    var t39 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t39)
    var t15 int
    var t38 int = 13
    t15 = t38
    var t36 string = _goml_ToString_isize_to_string(t15)
    _goml_runtime_core_string_println(t36)
    var t16 int = 0
    var t34 string = _goml_ToString_isize_to_string(t16)
    _goml_runtime_core_string_println(t34)
    var t17 bool = true
    var t32 string = _goml_ToString_bool_to_string(t17)
    _goml_runtime_core_string_println(t32)
    var t18 bool = false
    var t30 string = _goml_ToString_bool_to_string(t18)
    _goml_runtime_core_string_println(t30)
    var t19 _goml_Option__isize = _goml_Option__isize{
        _p0: 15,
        _tag: 1,
    }
    var t20 int = take_once(t19)
    var t28 string = _goml_ToString_isize_to_string(t20)
    _goml_runtime_core_string_println(t28)
    var t21 int
    var t27 int = 17
    t21 = t27
    var t25 string = _goml_ToString_isize_to_string(t21)
    _goml_runtime_core_string_println(t25)
    var t22 int = sum_boxed(boxed)
    var t23 string = _goml_ToString_isize_to_string(t22)
    _goml_runtime_core_string_println(t23)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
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

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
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
