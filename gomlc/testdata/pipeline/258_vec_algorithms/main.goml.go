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

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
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

func vec_new__int() *_goml_vec_int {
    return &_goml_vec_int{
        items: nil,
    }
}

func vec_with_capacity__int(capacity int) *_goml_vec_int {
    return &_goml_vec_int{
        items: make([]int, 0, capacity),
    }
}

func vec_push__int(vec *_goml_vec_int, elem int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_set__int(vec *_goml_vec_int, index int, value int) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__int(vec *_goml_vec_int) int {
    return int(len(vec.items))
}

func vec_truncate__int(vec *_goml_vec_int, new_len int) struct{} {
    if new_len < 0 {
        panic("negative vector length")
    }
    if new_len < int(len(vec.items)) {
        clear(vec.items[new_len:int(len(vec.items))])
        vec.items = vec.items[0:new_len]
    }
    return struct{}{}
}

type _goml_vec_string struct {
    items []string
}

func vec_with_capacity__string(capacity int) *_goml_vec_string {
    return &_goml_vec_string{
        items: make([]string, 0, capacity),
    }
}

func vec_push__string(vec *_goml_vec_string, elem string) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__string(vec *_goml_vec_string, index int) string {
    return vec.items[index]
}

func vec_set__string(vec *_goml_vec_string, index int, value string) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__string(vec *_goml_vec_string) int {
    return int(len(vec.items))
}

type _goml_vec_Tuple2_int_int struct {
    items []_goml_Tuple2_int_int
}

func vec_with_capacity__Tuple2_int_int(capacity int) *_goml_vec_Tuple2_int_int {
    return &_goml_vec_Tuple2_int_int{
        items: make([]_goml_Tuple2_int_int, 0, capacity),
    }
}

func vec_push__Tuple2_int_int(vec *_goml_vec_Tuple2_int_int, elem _goml_Tuple2_int_int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Tuple2_int_int(vec *_goml_vec_Tuple2_int_int, index int) _goml_Tuple2_int_int {
    return vec.items[index]
}

func vec_set__Tuple2_int_int(vec *_goml_vec_Tuple2_int_int, index int, value _goml_Tuple2_int_int) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__Tuple2_int_int(vec *_goml_vec_Tuple2_int_int) int {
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

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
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

type closure_env_main_1 struct {}

type closure_env_main_2 struct {}

type closure_env_main_3 struct {}

type closure_env_main_4 struct {}

type closure_env_main_5 struct {}

type closure_env_main_6 struct {}

type closure_env_main_7 struct {}

type closure_env_main_8 struct {}

type closure_env_main_9 struct {}

type closure_env_Vec_isize_dedup_0 struct {}

type closure_env_Vec_string_sort_by_ordering_0 struct {
    compare func(string, string) _goml_Ordering
}

type closure_env_Vec_isize_isize_sort_by_ordering_0 struct {
    compare func(_goml_Tuple2_int_int, _goml_Tuple2_int_int) _goml_Ordering
}

type closure_env_goml_builtin_range_0 struct {
    current *_goml_ref_int
    end int
}

type closure_env_Vec_isize_iter_0 struct {
    index *_goml_ref_int
    len int
    self *_goml_vec_int
}

type _goml_FrozenVec__isize struct {
    values *_goml_vec_int
}

type _goml_Ordering uint8

const (
    _goml_Less _goml_Ordering = 0
    _goml_Equal _goml_Ordering = 1
    _goml_Greater _goml_Ordering = 2
)

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func main0() struct{} {
    var t0 [8]int = [8]int{3, 1, 4, 1, 5, 9, 2, 6}
    var values *_goml_vec_int = func(values [8]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [8]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t0)
    var t1 closure_env_main_0 = closure_env_main_0{}
    var t2 func(int) bool = func(p0 int) bool {
        return closure_main_0_apply(t1, p0)
    }
    var t3 _goml_Option__isize = _goml_Vec_isize_position(values, t2)
    var t4 int = _goml_Option_isize_unwrap_or(t3, -1)
    var t5 string = isize_to_string(t4)
    println__T_string(t5)
    var t6 closure_env_main_1 = closure_env_main_1{}
    var t7 func(int) bool = func(p0 int) bool {
        return closure_main_1_apply(t6, p0)
    }
    var t8 _goml_Option__isize = _goml_Vec_isize_position(values, t7)
    var t9 int = _goml_Option_isize_unwrap_or(t8, -1)
    var t10 string = isize_to_string(t9)
    println__T_string(t10)
    var t11 closure_env_main_2 = closure_env_main_2{}
    var t12 func(int, int) int = func(p0 int, p1 int) int {
        return closure_main_2_apply(t11, p0, p1)
    }
    _goml_Vec_isize_sort_by(values, t12)
    var t13 string = _goml_Vec_isize_join(values, ",")
    println__T_string(t13)
    _goml_Vec_isize_dedup(values)
    var t14 string = _goml_Vec_isize_join(values, ",")
    println__T_string(t14)
    var t15 [5]int = [5]int{1, 2, 4, 4, 5}
    var ordered *_goml_vec_int = func(values [5]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [5]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t15)
    var t16 closure_env_main_3 = closure_env_main_3{}
    var t17 func(int) int = func(p0 int) int {
        return closure_main_3_apply(t16, p0)
    }
    var t18 _goml_Option__isize = _goml_Vec_isize_binary_search_by(ordered, t17)
    var t19 int = _goml_Option_isize_unwrap_or(t18, -1)
    var t20 string = isize_to_string(t19)
    println__T_string(t20)
    var t21 closure_env_main_4 = closure_env_main_4{}
    var t22 func(int) int = func(p0 int) int {
        return closure_main_4_apply(t21, p0)
    }
    var t23 _goml_Option__isize = _goml_Vec_isize_binary_search_by(ordered, t22)
    var t24 int = _goml_Option_isize_unwrap_or(t23, -1)
    var t25 string = isize_to_string(t24)
    println__T_string(t25)
    var t26 closure_env_main_5 = closure_env_main_5{}
    var t27 func(int, int) int = func(p0 int, p1 int) int {
        return closure_main_5_apply(t26, p0, p1)
    }
    var t28 _goml_Option__isize = _goml_Vec_isize_min_by(ordered, t27)
    var t29 int = _goml_Option_isize_unwrap_or(t28, 0)
    var t30 string = isize_to_string(t29)
    println__T_string(t30)
    var t31 closure_env_main_6 = closure_env_main_6{}
    var t32 func(int, int) int = func(p0 int, p1 int) int {
        return closure_main_6_apply(t31, p0, p1)
    }
    var t33 _goml_Option__isize = _goml_Vec_isize_max_by(ordered, t32)
    var t34 int = _goml_Option_isize_unwrap_or(t33, 0)
    var t35 string = isize_to_string(t34)
    println__T_string(t35)
    var t36 [3]string = [3]string{"beta", "alpha", "gamma"}
    var names *_goml_vec_string = func(values [3]string) *_goml_vec_string {
        var storage struct {
            vector _goml_vec_string
            values [3]string
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t36)
    var t37 closure_env_main_7 = closure_env_main_7{}
    var t38 func(string, string) _goml_Ordering = func(p0 string, p1 string) _goml_Ordering {
        return closure_main_7_apply(t37, p0, p1)
    }
    _goml_Vec_string_sort_by_ordering(names, t38)
    var t39 string = _goml_Vec_string_join(names, "|")
    var t93 string = _goml_ToString_string_to_string(t39)
    _goml_runtime_core_string_println(t93)
    var t40 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: 1,
        _1: 2,
    }
    var t41 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: 1,
        _1: 1,
    }
    var t42 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: 0,
        _1: 9,
    }
    var t43 [3]_goml_Tuple2_int_int = [3]_goml_Tuple2_int_int{t40, t41, t42}
    var pairs *_goml_vec_Tuple2_int_int = func(values [3]_goml_Tuple2_int_int) *_goml_vec_Tuple2_int_int {
        var storage struct {
            vector _goml_vec_Tuple2_int_int
            values [3]_goml_Tuple2_int_int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t43)
    var t44 closure_env_main_8 = closure_env_main_8{}
    var t45 func(_goml_Tuple2_int_int, _goml_Tuple2_int_int) _goml_Ordering = func(p0 _goml_Tuple2_int_int, p1 _goml_Tuple2_int_int) _goml_Ordering {
        return closure_main_8_apply(t44, p0, p1)
    }
    _goml_Vec_isize_isize_sort_by_ordering(pairs, t45)
    var t46 int = vec_len__Tuple2_int_int(pairs)
    var t47 string = __goml_builtin_int_to_string(t46)
    var t89 string = _goml_ToString_string_to_string(t47)
    _goml_runtime_core_string_println(t89)
    var t48 [3]int = [3]int{7, 8, 9}
    var t49 *_goml_vec_int = func(values [3]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [3]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t48)
    var view []int
    var start int = 0
    var end int = 2
    view = func(p0 *_goml_vec_int, p1 int, p2 int) []int {
        var view []int = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(t49, start, end)
    var t50 bool = _goml_Slice_isize_contains(view, 8)
    var t51 string = _goml_runtime_core_bool_to_string(t50)
    var t85 string = _goml_ToString_string_to_string(t51)
    _goml_runtime_core_string_println(t85)
    var t52 bool = _goml_Slice_isize_contains(view, 9)
    var t53 string = _goml_runtime_core_bool_to_string(t52)
    var t82 string = _goml_ToString_string_to_string(t53)
    _goml_runtime_core_string_println(t82)
    var t54 [2]int = [2]int{1, 2}
    var t55 *_goml_vec_int = func(values [2]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [2]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t54)
    var frozen _goml_FrozenVec__isize
    var t80 *_goml_vec_int = _goml_Vec_isize_copy(t55)
    var t81 _goml_FrozenVec__isize = _goml_FrozenVec__isize{
        values: t80,
    }
    frozen = t81
    var t56 bool = _goml_FrozenVec_isize_contains(frozen, 1)
    var t57 string = _goml_runtime_core_bool_to_string(t56)
    var t77 string = _goml_ToString_string_to_string(t57)
    _goml_runtime_core_string_println(t77)
    var t58 bool = _goml_FrozenVec_isize_contains(frozen, 3)
    var t59 string = _goml_runtime_core_bool_to_string(t58)
    var t74 string = _goml_ToString_string_to_string(t59)
    _goml_runtime_core_string_println(t74)
    var empty *_goml_vec_int = vec_new__int()
    var t60 string = _goml_Vec_isize_join(empty, ",")
    var t71 string = _goml_ToString_string_to_string(t60)
    _goml_runtime_core_string_println(t71)
    var t61 closure_env_main_9 = closure_env_main_9{}
    var t62 func(int, int) int = func(p0 int, p1 int) int {
        return closure_main_9_apply(t61, p0, p1)
    }
    var t63 _goml_Option__isize = _goml_Vec_isize_min_by(empty, t62)
    var t64 bool
    var t69 bool = _goml_Option_isize_is_some(t63)
    t64 = !t69
    var t65 string = _goml_runtime_core_bool_to_string(t64)
    var t66 string = _goml_ToString_string_to_string(t65)
    _goml_runtime_core_string_println(t66)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_isize_position(self *_goml_vec_int, predicate func(int) bool) _goml_Option__isize {
    var t0 int = vec_len__int(self)
    var t1 _goml_FnIterator__isize
    var start int = 0
    var current *_goml_ref_int = ref__int(start)
    var t8 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t0,
    }
    var t9 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t8)
    }
    t1 = _goml_FnIterator_isize_from_fn(t9)
    var for_iter _goml_FnIterator__isize = t1
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t6 func() _goml_Option__isize = for_iter.next_fn
        for_next = t6()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t2 int = for_next._p0
            var t3 int = vec_get__int(self, t2)
            if predicate(t3) {
                return _goml_Option__isize{
                    _p0: t2,
                    _tag: 1,
                }
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    return _goml_Option__isize{
        _tag: 0,
    }
}

func _goml_Option_isize_unwrap_or(self _goml_Option__isize, fallback int) int {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        return self._p0
    default:
        panic("non-exhaustive match")
    }
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_Vec_isize_sort_by(self *_goml_vec_int, compare func(int, int) int) struct{} {
    _goml_Vec_isize_stable_sort_by(self, compare)
    return struct{}{}
}

func _goml_Vec_isize_join(self *_goml_vec_int, separator string) string {
    var t0 int = vec_len__int(self)
    var parts *_goml_vec_string = vec_with_capacity__string(t0)
    var t1 int = vec_len__int(self)
    var t2 _goml_FnIterator__isize
    var start_1 int = 0
    var current_1 *_goml_ref_int = ref__int(start_1)
    var t28 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current_1,
        end: t1,
    }
    var t29 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t28)
    }
    t2 = _goml_FnIterator_isize_from_fn(t29)
    var for_iter _goml_FnIterator__isize = t2
    Loop_loop0:
    for {
        var for_next_1 _goml_Option__isize
        var t26 func() _goml_Option__isize = for_iter.next_fn
        for_next_1 = t26()
        switch for_next_1._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t21 int = for_next_1._p0
            var t22 int = vec_get__int(self, t21)
            var t23 string = __goml_builtin_int_to_string(t22)
            vec_push__string(parts, t23)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var t3 int = vec_len__string(parts)
    var t4 int = t3 * 2
    var result *_goml_vec_string = vec_with_capacity__string(t4)
    var t5 int = vec_len__string(parts)
    var t6 _goml_FnIterator__isize
    var start int = 0
    var current *_goml_ref_int = ref__int(start)
    var t15 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t5,
    }
    var t16 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t15)
    }
    t6 = _goml_FnIterator_isize_from_fn(t16)
    var for_iter_1 _goml_FnIterator__isize = t6
    Loop_loop1:
    for {
        var for_next _goml_Option__isize
        var t13 func() _goml_Option__isize = for_iter_1.next_fn
        for_next = t13()
        switch for_next._tag {
        case 0:
            break Loop_loop1
        case 1:
            var t8 int = for_next._p0
            if t8 > 0 {
                vec_push__string(result, separator)
            }
            var t10 string = vec_get__string(parts, t8)
            vec_push__string(result, t10)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return __goml_builtin_string_concat(result)
}

func _goml_Vec_isize_dedup(self *_goml_vec_int) struct{} {
    var t0 closure_env_Vec_isize_dedup_0 = closure_env_Vec_isize_dedup_0{}
    var t1 func(int, int) bool = func(p0 int, p1 int) bool {
        return closure_Vec_isize_dedup_0_apply(t0, p0, p1)
    }
    _goml_Vec_isize_dedup_by(self, t1)
    return struct{}{}
}

func _goml_Vec_isize_binary_search_by(self *_goml_vec_int, compare func(int) int) _goml_Option__isize {
    var low int = 0
    var high int = vec_len__int(self)
    for low < high {
        var t9 int = high - low
        var t10 int = t9 / 2
        var middle int = low + t10
        var t11 int = vec_get__int(self, middle)
        var t12 int = compare(t11)
        if t12 < 0 {
            low = middle + 1
            continue
        } else {
            high = middle
            continue
        }
    }
    var t0 int = vec_len__int(self)
    var t1 bool = low < t0
    var t2 bool
    if t1 {
        var t4 int = vec_get__int(self, low)
        var t5 int = compare(t4)
        t2 = t5 == 0
    } else {
        t2 = false
    }
    if t2 {
        return _goml_Option__isize{
            _p0: low,
            _tag: 1,
        }
    } else {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
}

func _goml_Vec_isize_min_by(self *_goml_vec_int, compare func(int, int) int) _goml_Option__isize {
    var t0 bool
    var t13 int = vec_len__int(self)
    t0 = t13 == 0
    if t0 {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var best int = vec_get__int(self, 0)
    var t1 int = vec_len__int(self)
    var t2 _goml_FnIterator__isize
    var start int = 1
    var current *_goml_ref_int = ref__int(start)
    var t9 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t1,
    }
    var t10 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t9)
    }
    t2 = _goml_FnIterator_isize_from_fn(t10)
    var for_iter _goml_FnIterator__isize = t2
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t7 func() _goml_Option__isize = for_iter.next_fn
        for_next = t7()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t4 int = for_next._p0
            var value int = vec_get__int(self, t4)
            var t5 int = compare(value, best)
            if t5 < 0 {
                best = value
                continue
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    return _goml_Option__isize{
        _p0: best,
        _tag: 1,
    }
}

func _goml_Vec_isize_max_by(self *_goml_vec_int, compare func(int, int) int) _goml_Option__isize {
    var t0 bool
    var t13 int = vec_len__int(self)
    t0 = t13 == 0
    if t0 {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var best int = vec_get__int(self, 0)
    var t1 int = vec_len__int(self)
    var t2 _goml_FnIterator__isize
    var start int = 1
    var current *_goml_ref_int = ref__int(start)
    var t9 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t1,
    }
    var t10 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t9)
    }
    t2 = _goml_FnIterator_isize_from_fn(t10)
    var for_iter _goml_FnIterator__isize = t2
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t7 func() _goml_Option__isize = for_iter.next_fn
        for_next = t7()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t4 int = for_next._p0
            var value int = vec_get__int(self, t4)
            var t5 int = compare(value, best)
            if t5 > 0 {
                best = value
                continue
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    return _goml_Option__isize{
        _p0: best,
        _tag: 1,
    }
}

func _goml_Vec_string_sort_by_ordering(self *_goml_vec_string, compare func(string, string) _goml_Ordering) struct{} {
    var t0 closure_env_Vec_string_sort_by_ordering_0 = closure_env_Vec_string_sort_by_ordering_0{
        compare: compare,
    }
    var t1 func(string, string) int = func(p0 string, p1 string) int {
        return closure_Vec_string_sort_by_ordering_0_apply(t0, p0, p1)
    }
    _goml_Vec_string_stable_sort_by(self, t1)
    return struct{}{}
}

func _goml_Vec_string_join(self *_goml_vec_string, separator string) string {
    var t0 int = vec_len__string(self)
    var parts *_goml_vec_string = vec_with_capacity__string(t0)
    var t1 int = vec_len__string(self)
    var t2 _goml_FnIterator__isize
    var start_1 int = 0
    var current_1 *_goml_ref_int = ref__int(start_1)
    var t27 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current_1,
        end: t1,
    }
    var t28 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t27)
    }
    t2 = _goml_FnIterator_isize_from_fn(t28)
    var for_iter _goml_FnIterator__isize = t2
    Loop_loop0:
    for {
        var for_next_1 _goml_Option__isize
        var t25 func() _goml_Option__isize = for_iter.next_fn
        for_next_1 = t25()
        switch for_next_1._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t21 int = for_next_1._p0
            var t22 string = vec_get__string(self, t21)
            var t23 string = t22
            vec_push__string(parts, t23)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var t3 int = vec_len__string(parts)
    var t4 int = t3 * 2
    var result *_goml_vec_string = vec_with_capacity__string(t4)
    var t5 int = vec_len__string(parts)
    var t6 _goml_FnIterator__isize
    var start int = 0
    var current *_goml_ref_int = ref__int(start)
    var t15 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t5,
    }
    var t16 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t15)
    }
    t6 = _goml_FnIterator_isize_from_fn(t16)
    var for_iter_1 _goml_FnIterator__isize = t6
    Loop_loop1:
    for {
        var for_next _goml_Option__isize
        var t13 func() _goml_Option__isize = for_iter_1.next_fn
        for_next = t13()
        switch for_next._tag {
        case 0:
            break Loop_loop1
        case 1:
            var t8 int = for_next._p0
            if t8 > 0 {
                vec_push__string(result, separator)
            }
            var t10 string = vec_get__string(parts, t8)
            vec_push__string(result, t10)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return __goml_builtin_string_concat(result)
}

func _goml_Vec_isize_isize_sort_by_ordering(self *_goml_vec_Tuple2_int_int, compare func(_goml_Tuple2_int_int, _goml_Tuple2_int_int) _goml_Ordering) struct{} {
    var t0 closure_env_Vec_isize_isize_sort_by_ordering_0 = closure_env_Vec_isize_isize_sort_by_ordering_0{
        compare: compare,
    }
    var t1 func(_goml_Tuple2_int_int, _goml_Tuple2_int_int) int = func(p0 _goml_Tuple2_int_int, p1 _goml_Tuple2_int_int) int {
        return closure_Vec_isize_isize_sort_by_ordering_0_apply(t0, p0, p1)
    }
    _goml_Vec_isize_isize_stable_sort_by(self, t1)
    return struct{}{}
}

func _goml_Slice_isize_contains(self []int, expected int) bool {
    var index int = 0
    Loop_loop0:
    for {
        var t0 int = len(self)
        if index < t0 {
            var t2 int = self[index]
            var t3 bool = t2 == expected
            if t3 {
                return true
            }
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    return false
}

func _goml_FrozenVec_isize_contains(self _goml_FrozenVec__isize, expected int) bool {
    var t0 *_goml_vec_int = self.values
    var for_iter _goml_FnIterator__isize = _goml_Vec_isize_iter(t0)
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t4 func() _goml_Option__isize = for_iter.next_fn
        for_next = t4()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t1 int = for_next._p0
            var t2 bool = t1 == expected
            if t2 {
                return true
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    return false
}

func _goml_ToString_string_to_string(self string) string {
    return self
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

func _goml_Vec_isize_stable_sort_by(self *_goml_vec_int, compare func(int, int) int) struct{} {
    var length int = vec_len__int(self)
    if length < 2 {
        return struct{}{}
    }
    var buffer *_goml_vec_int = vec_with_capacity__int(length)
    var t1 _goml_FnIterator__isize
    var start_1 int = 0
    var current_1 *_goml_ref_int = ref__int(start_1)
    var t52 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current_1,
        end: length,
    }
    var t53 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t52)
    }
    t1 = _goml_FnIterator_isize_from_fn(t53)
    var for_iter _goml_FnIterator__isize = t1
    Loop_loop0:
    for {
        var for_next_1 _goml_Option__isize
        var t50 func() _goml_Option__isize = for_iter.next_fn
        for_next_1 = t50()
        switch for_next_1._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t47 int = for_next_1._p0
            var t48 int = vec_get__int(self, t47)
            vec_push__int(buffer, t48)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var width int = 1
    for width < length {
        var left int = 0
        for left < length {
            var t16 int = left + width
            var middle int
            if t16 < length {
                middle = t16
            } else {
                middle = length
            }
            var t17 int = middle + width
            var right int
            if t17 < length {
                right = t17
            } else {
                right = length
            }
            var first int = left
            var second int = middle
            var output int = left
            Loop_loop4:
            for {
                var t30 bool = first < middle
                var t31 bool
                if t30 {
                    t31 = second < right
                } else {
                    t31 = false
                }
                if t31 {
                    var t32 int = vec_get__int(self, first)
                    var t33 int = vec_get__int(self, second)
                    var t34 int = compare(t32, t33)
                    if t34 <= 0 {
                        var index_2 int = output
                        vec_get__int(buffer, index_2)
                        var value_3 int = vec_get__int(self, first)
                        vec_set__int(buffer, index_2, value_3)
                        var compound_old_5 int = first
                        var compound_value_5 int = 1
                        first = compound_old_5 + compound_value_5
                    } else {
                        var index_3 int = output
                        vec_get__int(buffer, index_3)
                        var value_4 int = vec_get__int(self, second)
                        vec_set__int(buffer, index_3, value_4)
                        var compound_old_6 int = second
                        var compound_value_6 int = 1
                        second = compound_old_6 + compound_value_6
                    }
                    var compound_old_4 int = output
                    var compound_value_4 int = 1
                    output = compound_old_4 + compound_value_4
                    continue
                } else {
                    break Loop_loop4
                }
            }
            for first < middle {
                var index_1 int = output
                vec_get__int(buffer, index_1)
                var value_2 int = vec_get__int(self, first)
                vec_set__int(buffer, index_1, value_2)
                var compound_old_2 int = first
                var compound_value_2 int = 1
                first = compound_old_2 + compound_value_2
                var compound_old_3 int = output
                var compound_value_3 int = 1
                output = compound_old_3 + compound_value_3
            }
            for second < right {
                var index int = output
                vec_get__int(buffer, index)
                var value_1 int = vec_get__int(self, second)
                vec_set__int(buffer, index, value_1)
                var compound_old int = second
                var compound_value int = 1
                second = compound_old + compound_value
                var compound_old_1 int = output
                var compound_value_1 int = 1
                output = compound_old_1 + compound_value_1
            }
            left = right
        }
        var t3 _goml_FnIterator__isize
        var start int = 0
        var current *_goml_ref_int = ref__int(start)
        var t12 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
            current: current,
            end: length,
        }
        var t13 func() _goml_Option__isize = func() _goml_Option__isize {
            return closure_goml_builtin_range_0_apply(t12)
        }
        t3 = _goml_FnIterator_isize_from_fn(t13)
        var for_iter_1 _goml_FnIterator__isize = t3
        Loop_loop3:
        for {
            var for_next _goml_Option__isize
            var t10 func() _goml_Option__isize = for_iter_1.next_fn
            for_next = t10()
            switch for_next._tag {
            case 0:
                break Loop_loop3
            case 1:
                var t8 int = for_next._p0
                vec_get__int(self, t8)
                var value int = vec_get__int(buffer, t8)
                vec_set__int(self, t8, value)
                continue
            default:
                panic("non-exhaustive match")
            }
        }
        var t4 int = length / 2
        var t5 bool = width > t4
        var t6 int
        if t5 {
            t6 = length
        } else {
            t6 = width * 2
        }
        width = t6
    }
    return struct{}{}
}

func __goml_builtin_string_concat(values *_goml_vec_string) string {
    var length int = 0
    var value_index int = 0
    Loop_loop0:
    for {
        var t15 int = vec_len__string(values)
        if value_index < t15 {
            var compound_old_2 int = length
            var t17 string = vec_get__string(values, value_index)
            var compound_value_2 int = _goml_runtime_core_string_len(t17)
            length = compound_old_2 + compound_value_2
            var compound_old_3 int = value_index
            var compound_value_3 int = 1
            value_index = compound_old_3 + compound_value_3
            continue
        } else {
            break Loop_loop0
        }
    }
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(length)
    value_index = 0
    Loop_loop1:
    for {
        var t2 int = vec_len__string(values)
        if value_index < t2 {
            var value string = vec_get__string(values, value_index)
            var byte_index int = 0
            Loop_loop2:
            for {
                var t6 int = _goml_runtime_core_string_len(value)
                if byte_index < t6 {
                    var t8 uint8 = _goml_runtime_core_string_byte_get(value, byte_index)
                    vec_push__uint8(bytes, t8)
                    var compound_old_1 int = byte_index
                    var compound_value_1 int = 1
                    byte_index = compound_old_1 + compound_value_1
                    continue
                } else {
                    break Loop_loop2
                }
            }
            var compound_old int = value_index
            var compound_value int = 1
            value_index = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    return t0._1
}

func _goml_Vec_isize_dedup_by(self *_goml_vec_int, equal func(int, int) bool) struct{} {
    var t0 int = vec_len__int(self)
    if t0 < 2 {
        return struct{}{}
    }
    var output int = 1
    var t2 int = vec_len__int(self)
    var t3 _goml_FnIterator__isize
    var start int = 1
    var current *_goml_ref_int = ref__int(start)
    var t15 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t2,
    }
    var t16 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t15)
    }
    t3 = _goml_FnIterator_isize_from_fn(t16)
    var for_iter _goml_FnIterator__isize = t3
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t13 func() _goml_Option__isize = for_iter.next_fn
        for_next = t13()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t5 int = for_next._p0
            var value int = vec_get__int(self, t5)
            var t6 int = output - 1
            var t7 int = vec_get__int(self, t6)
            var t8 bool = equal(t7, value)
            if !t8 {
                var index int = output
                vec_get__int(self, index)
                vec_set__int(self, index, value)
                var compound_old int = output
                var compound_value int = 1
                output = compound_old + compound_value
                continue
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    vec_truncate__int(self, output)
    return struct{}{}
}

func std_cmp_Ord_string_cmp(self string, other string) _goml_Ordering {
    if self < other {
        return _goml_Less
    }
    if self > other {
        return _goml_Greater
    } else {
        return _goml_Equal
    }
}

func std_cmp_Ord_isize_cmp(self int, other int) _goml_Ordering {
    if self < other {
        return _goml_Less
    }
    if self > other {
        return _goml_Greater
    } else {
        return _goml_Equal
    }
}

func _goml_Vec_isize_copy(self *_goml_vec_int) *_goml_vec_int {
    var t0 int = vec_len__int(self)
    var result *_goml_vec_int = vec_with_capacity__int(t0)
    var index int = 0
    Loop_loop0:
    for {
        var t1 int = vec_len__int(self)
        if index < t1 {
            var t3 int = vec_get__int(self, index)
            vec_push__int(result, t3)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    return result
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

func _goml_FnIterator_isize_from_fn(next_fn func() _goml_Option__isize) _goml_FnIterator__isize {
    return _goml_FnIterator__isize{
        next_fn: next_fn,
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

func _goml_Vec_string_stable_sort_by(self *_goml_vec_string, compare func(string, string) int) struct{} {
    var length int = vec_len__string(self)
    if length < 2 {
        return struct{}{}
    }
    var buffer *_goml_vec_string = vec_with_capacity__string(length)
    var t1 _goml_FnIterator__isize
    var start_1 int = 0
    var current_1 *_goml_ref_int = ref__int(start_1)
    var t52 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current_1,
        end: length,
    }
    var t53 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t52)
    }
    t1 = _goml_FnIterator_isize_from_fn(t53)
    var for_iter _goml_FnIterator__isize = t1
    Loop_loop0:
    for {
        var for_next_1 _goml_Option__isize
        var t50 func() _goml_Option__isize = for_iter.next_fn
        for_next_1 = t50()
        switch for_next_1._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t47 int = for_next_1._p0
            var t48 string = vec_get__string(self, t47)
            vec_push__string(buffer, t48)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var width int = 1
    for width < length {
        var left int = 0
        for left < length {
            var t16 int = left + width
            var middle int
            if t16 < length {
                middle = t16
            } else {
                middle = length
            }
            var t17 int = middle + width
            var right int
            if t17 < length {
                right = t17
            } else {
                right = length
            }
            var first int = left
            var second int = middle
            var output int = left
            Loop_loop4:
            for {
                var t30 bool = first < middle
                var t31 bool
                if t30 {
                    t31 = second < right
                } else {
                    t31 = false
                }
                if t31 {
                    var t32 string = vec_get__string(self, first)
                    var t33 string = vec_get__string(self, second)
                    var t34 int = compare(t32, t33)
                    if t34 <= 0 {
                        var index_2 int = output
                        vec_get__string(buffer, index_2)
                        var value_3 string = vec_get__string(self, first)
                        vec_set__string(buffer, index_2, value_3)
                        var compound_old_5 int = first
                        var compound_value_5 int = 1
                        first = compound_old_5 + compound_value_5
                    } else {
                        var index_3 int = output
                        vec_get__string(buffer, index_3)
                        var value_4 string = vec_get__string(self, second)
                        vec_set__string(buffer, index_3, value_4)
                        var compound_old_6 int = second
                        var compound_value_6 int = 1
                        second = compound_old_6 + compound_value_6
                    }
                    var compound_old_4 int = output
                    var compound_value_4 int = 1
                    output = compound_old_4 + compound_value_4
                    continue
                } else {
                    break Loop_loop4
                }
            }
            for first < middle {
                var index_1 int = output
                vec_get__string(buffer, index_1)
                var value_2 string = vec_get__string(self, first)
                vec_set__string(buffer, index_1, value_2)
                var compound_old_2 int = first
                var compound_value_2 int = 1
                first = compound_old_2 + compound_value_2
                var compound_old_3 int = output
                var compound_value_3 int = 1
                output = compound_old_3 + compound_value_3
            }
            for second < right {
                var index int = output
                vec_get__string(buffer, index)
                var value_1 string = vec_get__string(self, second)
                vec_set__string(buffer, index, value_1)
                var compound_old int = second
                var compound_value int = 1
                second = compound_old + compound_value
                var compound_old_1 int = output
                var compound_value_1 int = 1
                output = compound_old_1 + compound_value_1
            }
            left = right
        }
        var t3 _goml_FnIterator__isize
        var start int = 0
        var current *_goml_ref_int = ref__int(start)
        var t12 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
            current: current,
            end: length,
        }
        var t13 func() _goml_Option__isize = func() _goml_Option__isize {
            return closure_goml_builtin_range_0_apply(t12)
        }
        t3 = _goml_FnIterator_isize_from_fn(t13)
        var for_iter_1 _goml_FnIterator__isize = t3
        Loop_loop3:
        for {
            var for_next _goml_Option__isize
            var t10 func() _goml_Option__isize = for_iter_1.next_fn
            for_next = t10()
            switch for_next._tag {
            case 0:
                break Loop_loop3
            case 1:
                var t8 int = for_next._p0
                vec_get__string(self, t8)
                var value string = vec_get__string(buffer, t8)
                vec_set__string(self, t8, value)
                continue
            default:
                panic("non-exhaustive match")
            }
        }
        var t4 int = length / 2
        var t5 bool = width > t4
        var t6 int
        if t5 {
            t6 = length
        } else {
            t6 = width * 2
        }
        width = t6
    }
    return struct{}{}
}

func _goml_Vec_isize_isize_stable_sort_by(self *_goml_vec_Tuple2_int_int, compare func(_goml_Tuple2_int_int, _goml_Tuple2_int_int) int) struct{} {
    var length int = vec_len__Tuple2_int_int(self)
    if length < 2 {
        return struct{}{}
    }
    var buffer *_goml_vec_Tuple2_int_int = vec_with_capacity__Tuple2_int_int(length)
    var t1 _goml_FnIterator__isize
    var start_1 int = 0
    var current_1 *_goml_ref_int = ref__int(start_1)
    var t52 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current_1,
        end: length,
    }
    var t53 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t52)
    }
    t1 = _goml_FnIterator_isize_from_fn(t53)
    var for_iter _goml_FnIterator__isize = t1
    Loop_loop0:
    for {
        var for_next_1 _goml_Option__isize
        var t50 func() _goml_Option__isize = for_iter.next_fn
        for_next_1 = t50()
        switch for_next_1._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t47 int = for_next_1._p0
            var t48 _goml_Tuple2_int_int = vec_get__Tuple2_int_int(self, t47)
            vec_push__Tuple2_int_int(buffer, t48)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var width int = 1
    for width < length {
        var left int = 0
        for left < length {
            var t16 int = left + width
            var middle int
            if t16 < length {
                middle = t16
            } else {
                middle = length
            }
            var t17 int = middle + width
            var right int
            if t17 < length {
                right = t17
            } else {
                right = length
            }
            var first int = left
            var second int = middle
            var output int = left
            Loop_loop4:
            for {
                var t30 bool = first < middle
                var t31 bool
                if t30 {
                    t31 = second < right
                } else {
                    t31 = false
                }
                if t31 {
                    var t32 _goml_Tuple2_int_int = vec_get__Tuple2_int_int(self, first)
                    var t33 _goml_Tuple2_int_int = vec_get__Tuple2_int_int(self, second)
                    var t34 int = compare(t32, t33)
                    if t34 <= 0 {
                        var index_2 int = output
                        vec_get__Tuple2_int_int(buffer, index_2)
                        var value_3 _goml_Tuple2_int_int = vec_get__Tuple2_int_int(self, first)
                        vec_set__Tuple2_int_int(buffer, index_2, value_3)
                        var compound_old_5 int = first
                        var compound_value_5 int = 1
                        first = compound_old_5 + compound_value_5
                    } else {
                        var index_3 int = output
                        vec_get__Tuple2_int_int(buffer, index_3)
                        var value_4 _goml_Tuple2_int_int = vec_get__Tuple2_int_int(self, second)
                        vec_set__Tuple2_int_int(buffer, index_3, value_4)
                        var compound_old_6 int = second
                        var compound_value_6 int = 1
                        second = compound_old_6 + compound_value_6
                    }
                    var compound_old_4 int = output
                    var compound_value_4 int = 1
                    output = compound_old_4 + compound_value_4
                    continue
                } else {
                    break Loop_loop4
                }
            }
            for first < middle {
                var index_1 int = output
                vec_get__Tuple2_int_int(buffer, index_1)
                var value_2 _goml_Tuple2_int_int = vec_get__Tuple2_int_int(self, first)
                vec_set__Tuple2_int_int(buffer, index_1, value_2)
                var compound_old_2 int = first
                var compound_value_2 int = 1
                first = compound_old_2 + compound_value_2
                var compound_old_3 int = output
                var compound_value_3 int = 1
                output = compound_old_3 + compound_value_3
            }
            for second < right {
                var index int = output
                vec_get__Tuple2_int_int(buffer, index)
                var value_1 _goml_Tuple2_int_int = vec_get__Tuple2_int_int(self, second)
                vec_set__Tuple2_int_int(buffer, index, value_1)
                var compound_old int = second
                var compound_value int = 1
                second = compound_old + compound_value
                var compound_old_1 int = output
                var compound_value_1 int = 1
                output = compound_old_1 + compound_value_1
            }
            left = right
        }
        var t3 _goml_FnIterator__isize
        var start int = 0
        var current *_goml_ref_int = ref__int(start)
        var t12 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
            current: current,
            end: length,
        }
        var t13 func() _goml_Option__isize = func() _goml_Option__isize {
            return closure_goml_builtin_range_0_apply(t12)
        }
        t3 = _goml_FnIterator_isize_from_fn(t13)
        var for_iter_1 _goml_FnIterator__isize = t3
        Loop_loop3:
        for {
            var for_next _goml_Option__isize
            var t10 func() _goml_Option__isize = for_iter_1.next_fn
            for_next = t10()
            switch for_next._tag {
            case 0:
                break Loop_loop3
            case 1:
                var t8 int = for_next._p0
                vec_get__Tuple2_int_int(self, t8)
                var value _goml_Tuple2_int_int = vec_get__Tuple2_int_int(buffer, t8)
                vec_set__Tuple2_int_int(self, t8, value)
                continue
            default:
                panic("non-exhaustive match")
            }
        }
        var t4 int = length / 2
        var t5 bool = width > t4
        var t6 int
        if t5 {
            t6 = length
        } else {
            t6 = width * 2
        }
        width = t6
    }
    return struct{}{}
}

func _goml_Vec_isize_iter(self *_goml_vec_int) _goml_FnIterator__isize {
    var index *_goml_ref_int = ref__int(0)
    var len_ int = vec_len__int(self)
    var t0 closure_env_Vec_isize_iter_0 = closure_env_Vec_isize_iter_0{
        index: index,
        len: len_,
        self: self,
    }
    var t1 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_Vec_isize_iter_0_apply(t0)
    }
    return _goml_FnIterator__isize{
        next_fn: t1,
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

func closure_main_0_apply(env closure_env_main_0, value int) bool {
    return value == 5
}

func closure_main_1_apply(env closure_env_main_1, value int) bool {
    return value == 99
}

func closure_main_2_apply(env closure_env_main_2, left int, right int) int {
    return left - right
}

func closure_main_3_apply(env closure_env_main_3, value int) int {
    return value - 4
}

func closure_main_4_apply(env closure_env_main_4, value int) int {
    return value - 3
}

func closure_main_5_apply(env closure_env_main_5, left int, right int) int {
    return left - right
}

func closure_main_6_apply(env closure_env_main_6, left int, right int) int {
    return left - right
}

func closure_main_7_apply(env closure_env_main_7, left string, right string) _goml_Ordering {
    return std_cmp_Ord_string_cmp(left, right)
}

func closure_main_8_apply(env closure_env_main_8, left _goml_Tuple2_int_int, right _goml_Tuple2_int_int) _goml_Ordering {
    var t0 int = left._0
    var t1 int = right._0
    return std_cmp_Ord_isize_cmp(t0, t1)
}

func closure_main_9_apply(env closure_env_main_9, left int, right int) int {
    return left - right
}

func closure_Vec_isize_dedup_0_apply(env closure_env_Vec_isize_dedup_0, left int, right int) bool {
    return left == right
}

func closure_Vec_string_sort_by_ordering_0_apply(env closure_env_Vec_string_sort_by_ordering_0, left string, right string) int {
    var compare func(string, string) _goml_Ordering = env.compare
    var t0 _goml_Ordering = compare(left, right)
    switch t0 {
    case _goml_Less:
        return -1
    case _goml_Equal:
        return 0
    case _goml_Greater:
        return 1
    default:
        panic("non-exhaustive match")
    }
}

func closure_Vec_isize_isize_sort_by_ordering_0_apply(env closure_env_Vec_isize_isize_sort_by_ordering_0, left _goml_Tuple2_int_int, right _goml_Tuple2_int_int) int {
    var compare func(_goml_Tuple2_int_int, _goml_Tuple2_int_int) _goml_Ordering = env.compare
    var t0 _goml_Ordering = compare(left, right)
    switch t0 {
    case _goml_Less:
        return -1
    case _goml_Equal:
        return 0
    case _goml_Greater:
        return 1
    default:
        panic("non-exhaustive match")
    }
}

func closure_goml_builtin_range_0_apply(env closure_env_goml_builtin_range_0) _goml_Option__isize {
    var current *_goml_ref_int = env.current
    var end int = env.end
    var value int = ref_get__int(current)
    if value < end {
        var t1 int = value + 1
        ref_set__int(current, t1)
        return _goml_Option__isize{
            _p0: value,
            _tag: 1,
        }
    } else {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
}

func closure_Vec_isize_iter_0_apply(env closure_env_Vec_isize_iter_0) _goml_Option__isize {
    var index *_goml_ref_int = env.index
    var len_ int = env.len
    var self *_goml_vec_int = env.self
    var current int = ref_get__int(index)
    if current < len_ {
        var value int = vec_get__int(self, current)
        var t1 int = current + 1
        ref_set__int(index, t1)
        return _goml_Option__isize{
            _p0: value,
            _tag: 1,
        }
    } else {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
}

func main() {
    main0()
}
