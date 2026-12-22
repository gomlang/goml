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

type _goml_vec_int struct {
    items []int
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_len__int(vec *_goml_vec_int) int {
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

type _goml_Option__MutSlice_of_isize struct {
    _p0 []int
    _tag uint8
}

type _goml_Option__Slice_of_isize struct {
    _p0 []int
    _tag uint8
}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func main0() struct{} {
    var t0 [5]int = [5]int{1, 2, 3, 4, 5}
    var values *_goml_vec_int = func(values [5]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [5]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t0)
    var view []int
    var start_1 int = 1
    var end int = 5
    view = func(p0 *_goml_vec_int, p1 int, p2 int) []int {
        var view []int = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(values, start_1, end)
    var index_1 int = 0
    _ = view[index_1]
    var value int = 20
    func(p0 []int, p1 int, p2 int) struct{} {
        p0[p1] = p2
        return struct{}{}
    }(view, index_1, value)
    var t2 bool = _goml_MutSlice_isize_set_checked(view, 9, 30)
    var t45 string = _goml_ToString_bool_to_string(t2)
    _goml_runtime_core_string_println(t45)
    var t3 bool = _goml_MutSlice_isize_set_checked(view, 1, 30)
    var t43 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t43)
    var t4 bool = _goml_MutSlice_isize_copy_within(view, 0, 3, 1)
    var t41 string = _goml_ToString_bool_to_string(t4)
    _goml_runtime_core_string_println(t41)
    var t5 [2]int = [2]int{7, 8}
    var t6 *_goml_vec_int = func(values [2]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [2]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t5)
    var t7 []int
    var t39 int = _goml_Vec_isize_len(t6)
    t7 = func(p0 *_goml_vec_int, p1 int, p2 int) []int {
        var view []int = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(t6, 0, t39)
    var t8 bool
    var start int = 0
    t8 = func(p0 []int, p1 int, p2 []int) bool {
        if p1 < 0 || len(p2) > len(p0) - p1 {
            return false
        }
        copy(p0[p1:p1 + len(p2)], p2)
        return true
    }(view, start, t7)
    var t36 string = _goml_ToString_bool_to_string(t8)
    _goml_runtime_core_string_println(t36)
    var t9 _goml_Option__MutSlice_of_isize = _goml_MutSlice_isize_sub_checked(view, 1, 3)
    switch t9._tag {
    case 0:
    case 1:
        var t34 []int = t9._p0
        _goml_MutSlice_isize_fill(t34, 6)
    default:
        panic("non-exhaustive match")
    }
    var for_limit int = vec_len__int(values)
    for for_index := 0; for_index < for_limit; for_index++ {
        var for_item int = vec_get__int(values, for_index)
        var t32 string = _goml_ToString_isize_to_string(for_item)
        _goml_runtime_core_string_println(t32)
    }
    var t10 _goml_Option__Slice_of_isize = _goml_Vec_isize_slice_checked(values, -1, 2)
    var t11 bool
    var t28 bool = _goml_Option_Slice_isize_is_some(t10)
    t11 = !t28
    var t26 string = _goml_ToString_bool_to_string(t11)
    _goml_runtime_core_string_println(t26)
    var t12 []int = view
    var t13 _goml_Option__isize
    var index int = 10
    var t19 bool = index < 0
    var t20 bool
    if t19 {
        t20 = true
    } else {
        var t23 int = _goml_Slice_isize_len(t12)
        t20 = index >= t23
    }
    if t20 {
        t13 = _goml_Option__isize{
            _tag: 0,
        }
        var t14 bool
        var t17 bool = _goml_Option_isize_is_some(t13)
        t14 = !t17
        var t15 string = _goml_ToString_bool_to_string(t14)
        _goml_runtime_core_string_println(t15)
        return struct{}{}
    } else {
        var t21 int = t12[index]
        var t22 _goml_Option__isize = _goml_Option__isize{
            _p0: t21,
            _tag: 1,
        }
        t13 = t22
        var t14 bool
        var t17 bool = _goml_Option_isize_is_some(t13)
        t14 = !t17
        var t15 string = _goml_ToString_bool_to_string(t14)
        _goml_runtime_core_string_println(t15)
        return struct{}{}
    }
}

func _goml_MutSlice_isize_set_checked(self []int, index int, value int) bool {
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t3 int = len(self)
        t1 = index >= t3
    }
    if t1 {
        return false
    } else {
        _ = self[index]
        func(p0 []int, p1 int, p2 int) struct{} {
            p0[p1] = p2
            return struct{}{}
        }(self, index, value)
        return true
    }
}

func _goml_MutSlice_isize_copy_within(self []int, source_start int, source_end int, dest_start int) bool {
    var t0 bool = source_start < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = source_end < source_start
    }
    var t2 bool
    if t1 {
        t2 = true
    } else {
        var t8 int = len(self)
        t2 = source_end > t8
    }
    if t2 {
        return false
    } else {
        var t3 []int = self
        var t4 []int = func(p0 []int, p1 int, p2 int) []int {
            var view []int = p0[p1:p2]
            if p2 > len(p0) {
                panic("slice bounds out of range")
            }
            return view
        }(t3, source_start, source_end)
        return func(p0 []int, p1 int, p2 []int) bool {
            if p1 < 0 || len(p2) > len(p0) - p1 {
                return false
            }
            copy(p0[p1:p1 + len(p2)], p2)
            return true
        }(self, dest_start, t4)
    }
}

func _goml_MutSlice_isize_sub_checked(self []int, start int, end int) _goml_Option__MutSlice_of_isize {
    var t0 bool = start < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = end < start
    }
    var t2 bool
    if t1 {
        t2 = true
    } else {
        var t6 int = len(self)
        t2 = end > t6
    }
    if t2 {
        return _goml_Option__MutSlice_of_isize{
            _tag: 0,
        }
    } else {
        var t3 []int = func(p0 []int, p1 int, p2 int) []int {
            var view []int = p0[p1:p2]
            if p2 > len(p0) {
                panic("slice bounds out of range")
            }
            return view
        }(self, start, end)
        return _goml_Option__MutSlice_of_isize{
            _p0: t3,
            _tag: 1,
        }
    }
}

func _goml_MutSlice_isize_fill(self []int, value int) struct{} {
    var index int = 0
    Loop_loop0:
    for {
        var t0 int = len(self)
        if index < t0 {
            var index_1 int = index
            _ = self[index_1]
            func(p0 []int, p1 int, p2 int) struct{} {
                p0[p1] = p2
                return struct{}{}
            }(self, index_1, value)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func _goml_Vec_isize_slice_checked(self *_goml_vec_int, start int, end int) _goml_Option__Slice_of_isize {
    var t0 bool = start < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = end < start
    }
    var t2 bool
    if t1 {
        t2 = true
    } else {
        var t5 int = vec_len__int(self)
        t2 = end > t5
    }
    if t2 {
        return _goml_Option__Slice_of_isize{
            _tag: 0,
        }
    } else {
        var t3 []int = func(p0 *_goml_vec_int, p1 int, p2 int) []int {
            var view []int = p0.items[p1:p2]
            if p2 > len(p0.items) {
                panic("slice bounds out of range")
            }
            return view
        }(self, start, end)
        return _goml_Option__Slice_of_isize{
            _p0: t3,
            _tag: 1,
        }
    }
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
}

func _goml_Vec_isize_len(self *_goml_vec_int) int {
    return vec_len__int(self)
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_Option_Slice_isize_is_some(self _goml_Option__Slice_of_isize) bool {
    switch self._tag {
    case 0:
        return false
    case 1:
        return true
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Slice_isize_len(self []int) int {
    return len(self)
}

func _goml_Option_isize_is_some(self _goml_Option__isize) bool {
    switch self._tag {
    case 0:
        return false
    case 1:
        return true
    default:
        panic("non-exhaustive match")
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
