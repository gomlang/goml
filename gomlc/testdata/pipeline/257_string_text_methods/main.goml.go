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

func _goml_runtime_core_string_byte_slice(s string, start int, end int) string {
    return s[start:end]
}

func _goml_runtime_core_string_to_bytes(s string) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: []byte(s),
    }
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_char_from_uint32(value uint32) _goml_Tuple2_bool_char {
    return _goml_Tuple2_bool_char{
        _0: true,
        _1: rune(value),
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_string struct {
    items []string
}

func vec_new__string() *_goml_vec_string {
    return &_goml_vec_string{
        items: nil,
    }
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

func vec_truncate__string(vec *_goml_vec_string, new_len int) struct{} {
    if new_len < 0 {
        panic("negative vector length")
    }
    if new_len < int(len(vec.items)) {
        clear(vec.items[new_len:int(len(vec.items))])
        vec.items = vec.items[0:new_len]
    }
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

func vec_set__uint8(vec *_goml_vec_uint8, index int, value uint8) struct{} {
    vec.items[index] = value
    return struct{}{}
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

type _goml_Tuple2_string_string struct {
    _0 string
    _1 string
}

type _goml_Tuple2_char_int struct {
    _0 rune
    _1 int
}

type _goml_Tuple3_bool_char_int struct {
    _0 bool
    _1 rune
    _2 int
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
}

type _goml_Tuple2_bool_char struct {
    _0 bool
    _1 rune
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

type _goml_FnIterator__char struct {
    next_fn func() _goml_Option__char
}

type closure_env_goml_builtin_range_0 struct {
    current *_goml_ref_int
    end int
}

type closure_env_string_chars_0 struct {
    self string
    index *_goml_ref_int
}

type _goml_Ordering uint8

type _goml_Option__tuple_string_and_string struct {
    _p0 _goml_Tuple2_string_string
    _tag uint8
}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

type _goml_Option__char uint64

type _goml_Option__tuple_char_and_isize struct {
    _p0 _goml_Tuple2_char_int
    _tag uint8
}

func main0() struct{} {
    var text string = "  Héllo, World!  "
    var t0 string = string_trim(text)
    var t2 string = "[" + t0 + "]"
    println__T_string(t2)
    var t3 string = string_trim_start(text)
    var t5 string = "[" + t3 + "]"
    println__T_string(t5)
    var t6 string = string_trim_end(text)
    var t8 string = "[" + t6 + "]"
    println__T_string(t8)
    var t9 *_goml_vec_string = string_split(text, ",")
    var t10 string = _goml_Vec_string_join(t9, "|")
    println__T_string(t10)
    var t11 _goml_Option__tuple_string_and_string = string_split_once(text, ",")
    var t12 _goml_Tuple2_string_string = _goml_Tuple2_string_string{
        _0: "",
        _1: "",
    }
    var t13 _goml_Tuple2_string_string = _goml_Option_string_string_unwrap_or(t11, t12)
    var t14 string = t13._1
    println__T_string(t14)
    var t15 *_goml_vec_string = string_lines(text)
    var t16 int = _goml_Vec_string_len(t15)
    var t17 string = isize_to_string(t16)
    println__T_string(t17)
    var t18 _goml_Option__isize = string_find(text, "World")
    var t19 int = _goml_Option_isize_unwrap_or(t18, -1)
    var t20 string = isize_to_string(t19)
    println__T_string(t20)
    var t21 _goml_Option__isize = string_rfind(text, "l")
    var t22 int = _goml_Option_isize_unwrap_or(t21, -1)
    var t23 string = isize_to_string(t22)
    println__T_string(t23)
    var t24 _goml_Option__isize
    var expected string = "lo"
    t24 = string_find(text, expected)
    var t25 int = _goml_Option_isize_unwrap_or(t24, -1)
    var t26 string = __goml_builtin_int_to_string(t25)
    var t64 string = _goml_ToString_string_to_string(t26)
    _goml_runtime_core_string_println(t64)
    var t27 bool = string_starts_with_at(text, 2, "Hé")
    var t28 string = _goml_runtime_core_bool_to_string(t27)
    var t61 string = _goml_ToString_string_to_string(t28)
    _goml_runtime_core_string_println(t61)
    var t29 int = string_char_count(text)
    var t30 string = __goml_builtin_int_to_string(t29)
    var t58 string = _goml_ToString_string_to_string(t30)
    _goml_runtime_core_string_println(t58)
    var t31 _goml_Option__string = string_slice_chars(text, 2, 7)
    var t32 string
    var fallback string = "none"
    switch t31._tag {
    case 0:
        t32 = fallback
    case 1:
        t32 = t31._p0
    default:
        panic("non-exhaustive match")
    }
    var t55 string = _goml_ToString_string_to_string(t32)
    _goml_runtime_core_string_println(t55)
    var t33 string = string_replace(text, "l", "L")
    var t53 string = _goml_ToString_string_to_string(t33)
    _goml_runtime_core_string_println(t53)
    var t34 string = string_repeat("ab", 3)
    var t51 string = _goml_ToString_string_to_string(t34)
    _goml_runtime_core_string_println(t51)
    var t35 bool = string_is_ascii(text)
    var t36 string = _goml_runtime_core_bool_to_string(t35)
    var t48 string = _goml_ToString_string_to_string(t36)
    _goml_runtime_core_string_println(t48)
    var t37 bool = string_eq_ignore_ascii_case("ABC", "abc")
    var t38 string = _goml_runtime_core_bool_to_string(t37)
    var t45 string = _goml_ToString_string_to_string(t38)
    _goml_runtime_core_string_println(t45)
    var t39 string = string_to_ascii_lowercase("AbC")
    var t43 string = _goml_ToString_string_to_string(t39)
    _goml_runtime_core_string_println(t43)
    var t40 string = string_to_ascii_uppercase("aBc")
    var t41 string = _goml_ToString_string_to_string(t40)
    _goml_runtime_core_string_println(t41)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func string_trim(self string) string {
    var t0 string = string_trim_start(self)
    return string_trim_end(t0)
}

func string_trim_start(self string) string {
    var start int = 0
    Loop_loop0:
    for {
        var t3 int = _goml_runtime_core_string_len(self)
        var t4 bool = start < t3
        var t5 bool
        if t4 {
            var t8 uint8 = _goml_runtime_core_string_byte_get(self, start)
            t5 = ascii_is_whitespace(t8)
        } else {
            t5 = false
        }
        if t5 {
            var compound_old int = start
            var compound_value int = 1
            start = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int = _goml_runtime_core_string_len(self)
    return string_byte_slice_1(self, start, t0)
}

func string_trim_end(self string) string {
    var end int = _goml_runtime_core_string_len(self)
    Loop_loop0:
    for {
        var t1 bool = end > 0
        var t2 bool
        if t1 {
            var t5 int = end - 1
            var t6 uint8 = _goml_runtime_core_string_byte_get(self, t5)
            t2 = ascii_is_whitespace(t6)
        } else {
            t2 = false
        }
        if t2 {
            var compound_old int = end
            var compound_value int = 1
            end = compound_old - compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    var start int = 0
    return string_byte_slice_1(self, start, end)
}

func string_split(self string, separator string) *_goml_vec_string {
    var result *_goml_vec_string = vec_new__string()
    var separator_len int = _goml_runtime_core_string_len(separator)
    var value_len int = _goml_runtime_core_string_len(self)
    if separator_len == 0 {
        vec_push__string(result, self)
        return result
    }
    var start int = 0
    Loop_loop_expr0:
    for {
        var t1 _goml_Option__isize = string_find_from(self, separator, start)
        switch t1._tag {
        case 0:
            var t2 string = string_byte_slice_1(self, start, value_len)
            vec_push__string(result, t2)
            break Loop_loop_expr0
        case 1:
            var t5 int = t1._p0
            var t6 string = string_byte_slice_1(self, start, t5)
            vec_push__string(result, t6)
            start = t5 + separator_len
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return result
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

func string_split_once(self string, separator string) _goml_Option__tuple_string_and_string {
    var separator_len int = _goml_runtime_core_string_len(separator)
    var value_len int = _goml_runtime_core_string_len(self)
    if separator_len == 0 {
        return _goml_Option__tuple_string_and_string{
            _tag: 0,
        }
    }
    var t1 _goml_Option__isize = string_find_from(self, separator, 0)
    switch t1._tag {
    case 0:
        return _goml_Option__tuple_string_and_string{
            _tag: 0,
        }
    case 1:
        var t2 int = t1._p0
        var t3 string
        var start int = 0
        t3 = string_byte_slice_1(self, start, t2)
        var t4 int = t2 + separator_len
        var t5 string = string_byte_slice_1(self, t4, value_len)
        var t6 _goml_Tuple2_string_string = _goml_Tuple2_string_string{
            _0: t3,
            _1: t5,
        }
        return _goml_Option__tuple_string_and_string{
            _p0: t6,
            _tag: 1,
        }
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Option_string_string_unwrap_or(self _goml_Option__tuple_string_and_string, fallback _goml_Tuple2_string_string) _goml_Tuple2_string_string {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        return self._p0
    default:
        panic("non-exhaustive match")
    }
}

func string_lines(self string) *_goml_vec_string {
    var result *_goml_vec_string = string_split(self, "\n")
    var t0 bool
    var t36 int = vec_len__string(result)
    t0 = t36 == 0
    var t1 bool = !t0
    var t2 bool
    if t1 {
        var t31 int = vec_len__string(result)
        var t32 int = t31 - 1
        var t33 string = vec_get__string(result, t32)
        t2 = t33 == ""
    } else {
        t2 = false
    }
    if t2 {
        var len_ int = _goml_Vec_string_len(result)
        if len_ != 0 {
            var t28 int = len_ - 1
            vec_get__string(result, t28)
            var t29 int = len_ - 1
            _goml_Vec_string_truncate(result, t29)
        }
    }
    var t3 int = vec_len__string(result)
    var t4 _goml_FnIterator__isize
    var start_1 int = 0
    var current *_goml_ref_int = ref__int(start_1)
    var t23 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t3,
    }
    var t24 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t23)
    }
    t4 = _goml_FnIterator_isize_from_fn(t24)
    var for_iter _goml_FnIterator__isize = t4
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t21 func() _goml_Option__isize = for_iter.next_fn
        for_next = t21()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t5 int = for_next._p0
            var line string = vec_get__string(result, t5)
            var t6 int = _goml_runtime_core_string_len(line)
            var t7 bool = t6 > 0
            var t8 bool
            if t7 {
                var t14 int = _goml_runtime_core_string_len(line)
                var t15 int = t14 - 1
                var t16 uint8 = _goml_runtime_core_string_byte_get(line, t15)
                t8 = t16 == 13
            } else {
                t8 = false
            }
            if t8 {
                vec_get__string(result, t5)
                var t9 int = _goml_runtime_core_string_len(line)
                var t10 int = t9 - 1
                var value_1 string
                var start int = 0
                value_1 = string_byte_slice_1(line, start, t10)
                vec_set__string(result, t5, value_1)
                continue
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    return result
}

func _goml_Vec_string_len(self *_goml_vec_string) int {
    return vec_len__string(self)
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func string_find(self string, expected string) _goml_Option__isize {
    return string_find_from(self, expected, 0)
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

func string_rfind(self string, expected string) _goml_Option__isize {
    var value_len int = _goml_runtime_core_string_len(self)
    var expected_len int = _goml_runtime_core_string_len(expected)
    if expected_len > value_len {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var start int = value_len - expected_len
    for start >= 0 {
        if string_starts_with_at(self, start, expected) {
            return _goml_Option__isize{
                _p0: start,
                _tag: 1,
            }
        } else {
            var compound_old int = start
            var compound_value int = 1
            start = compound_old - compound_value
            continue
        }
    }
    return _goml_Option__isize{
        _tag: 0,
    }
}

func string_starts_with_at(self string, start int, prefix string) bool {
    var value_len int = _goml_runtime_core_string_len(self)
    var prefix_len int = _goml_runtime_core_string_len(prefix)
    var t0 bool = start < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = start > value_len
    }
    var t2 bool
    if t1 {
        t2 = true
    } else {
        var t10 int = value_len - start
        t2 = prefix_len > t10
    }
    if t2 {
        return false
    }
    var end int = start + prefix_len
    var t3 bool = string_is_char_boundary_1(self, start)
    var t4 bool
    if t3 {
        t4 = string_is_char_boundary_1(self, end)
    } else {
        t4 = false
    }
    if t4 {
        var t5 string = string_byte_slice_1(self, start, end)
        return t5 == prefix
    } else {
        return false
    }
}

func string_char_count(self string) int {
    var count int = 0
    var t0 _goml_FnIterator__char
    var index *_goml_ref_int = ref__int(0)
    var t5 closure_env_string_chars_0 = closure_env_string_chars_0{
        self: self,
        index: index,
    }
    var t6 func() _goml_Option__char = func() _goml_Option__char {
        return closure_string_chars_0_apply(t5)
    }
    t0 = _goml_FnIterator_char_from_fn(t6)
    var for_iter _goml_FnIterator__char = t0
    Loop_loop0:
    for {
        var for_next _goml_Option__char
        var t3 func() _goml_Option__char = for_iter.next_fn
        for_next = t3()
        if for_next != _goml_Option__char(0) {
            var compound_old int = count
            var compound_value int = 1
            count = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    return count
}

func string_slice_chars(self string, start int, end int) _goml_Option__string {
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
        var t26 int = _goml_runtime_core_string_len(self)
        t2 = end > t26
    }
    if t2 {
        return _goml_Option__string{
            _tag: 0,
        }
    }
    var offset int = 0
    var start_byte int = 0
    var t3 _goml_FnIterator__isize
    var start_1 int = 0
    var current *_goml_ref_int = ref__int(start_1)
    var t23 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: end,
    }
    var t24 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t23)
    }
    t3 = _goml_FnIterator_isize_from_fn(t24)
    var for_iter _goml_FnIterator__isize = t3
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t21 func() _goml_Option__isize = for_iter.next_fn
        for_next = t21()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t7 int = for_next._p0
            var t8 _goml_Option__tuple_char_and_isize
            var t15 _goml_Tuple3_bool_char_int = string_decode_utf8_at(self, offset)
            var t16 bool = t15._0
            var t17 rune = t15._1
            var t18 int = t15._2
            if t16 {
                var t19 _goml_Tuple2_char_int = _goml_Tuple2_char_int{
                    _0: t17,
                    _1: t18,
                }
                var t20 _goml_Option__tuple_char_and_isize = _goml_Option__tuple_char_and_isize{
                    _p0: t19,
                    _tag: 1,
                }
                t8 = t20
            } else {
                t8 = _goml_Option__tuple_char_and_isize{
                    _tag: 0,
                }
            }
            switch t8._tag {
            case 0:
                return _goml_Option__string{
                    _tag: 0,
                }
            case 1:
                var t12 int = t8._p0._1
                offset = offset + t12
            default:
                panic("non-exhaustive match")
            }
            var t9 int = t7 + 1
            if t9 == start {
                start_byte = offset
                continue
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    var t4 string = string_byte_slice_1(self, start_byte, offset)
    return _goml_Option__string{
        _p0: t4,
        _tag: 1,
    }
}

func string_replace(self string, expected string, replacement string) string {
    var t0 int = _goml_runtime_core_string_len(expected)
    if t0 == 0 {
        return self
    }
    var parts *_goml_vec_string = vec_new__string()
    var start int = 0
    Loop_loop_expr0:
    for {
        var t3 _goml_Option__isize = string_find_from(self, expected, start)
        switch t3._tag {
        case 0:
            var t4 int = _goml_runtime_core_string_len(self)
            var t5 string = string_byte_slice_1(self, start, t4)
            vec_push__string(parts, t5)
            break Loop_loop_expr0
        case 1:
            var t9 int = t3._p0
            var t10 string = string_byte_slice_1(self, start, t9)
            vec_push__string(parts, t10)
            vec_push__string(parts, replacement)
            var t11 int = _goml_runtime_core_string_len(expected)
            start = t9 + t11
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return __goml_builtin_string_concat(parts)
}

func string_repeat(self string, count int) string {
    var t0 bool = count <= 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t11 int = _goml_runtime_core_string_len(self)
        t1 = t11 == 0
    }
    if t1 {
        return ""
    }
    var parts *_goml_vec_string = vec_with_capacity__string(count)
    var t2 _goml_FnIterator__isize
    var start int = 0
    var current *_goml_ref_int = ref__int(start)
    var t7 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: count,
    }
    var t8 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t7)
    }
    t2 = _goml_FnIterator_isize_from_fn(t8)
    var for_iter _goml_FnIterator__isize = t2
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t5 func() _goml_Option__isize = for_iter.next_fn
        for_next = t5()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            vec_push__string(parts, self)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return __goml_builtin_string_concat(parts)
}

func string_is_ascii(self string) bool {
    var t0 int = _goml_runtime_core_string_len(self)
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
            var t3 uint8 = _goml_runtime_core_string_byte_get(self, t2)
            if t3 > 127 {
                return false
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    return true
}

func string_eq_ignore_ascii_case(self string, other string) bool {
    var t0 int = _goml_runtime_core_string_len(self)
    var t1 int = _goml_runtime_core_string_len(other)
    if t0 != t1 {
        return false
    }
    var t3 int = _goml_runtime_core_string_len(self)
    var t4 _goml_FnIterator__isize
    var start int = 0
    var current *_goml_ref_int = ref__int(start)
    var t17 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t3,
    }
    var t18 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t17)
    }
    t4 = _goml_FnIterator_isize_from_fn(t18)
    var for_iter _goml_FnIterator__isize = t4
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t15 func() _goml_Option__isize = for_iter.next_fn
        for_next = t15()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t5 int = for_next._p0
            var t6 uint8 = _goml_runtime_core_string_byte_get(self, t5)
            var t7 uint8 = _goml_runtime_core_string_byte_get(other, t5)
            var t8 bool
            var t10 uint8 = ascii_to_lowercase(t6)
            var t11 uint8 = ascii_to_lowercase(t7)
            t8 = t10 == t11
            if !t8 {
                return false
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    return true
}

func string_to_ascii_lowercase(self string) string {
    var values *_goml_vec_uint8 = _goml_runtime_core_string_to_bytes(self)
    var t0 int = vec_len__uint8(values)
    var t1 _goml_FnIterator__isize
    var start int = 0
    var current *_goml_ref_int = ref__int(start)
    var t12 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t0,
    }
    var t13 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t12)
    }
    t1 = _goml_FnIterator_isize_from_fn(t13)
    var for_iter _goml_FnIterator__isize = t1
    var t4_lhs uint8 = 97
    var t4_rhs uint8 = 65
    var t4 uint8 = t4_lhs - t4_rhs
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t10 func() _goml_Option__isize = for_iter.next_fn
        for_next = t10()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t5 int = for_next._p0
            vec_get__uint8(values, t5)
            var t6 uint8 = vec_get__uint8(values, t5)
            var value uint8
            if ascii_is_uppercase(t6) {
                value = t6 + t4
            } else {
                value = t6
            }
            vec_set__uint8(values, t5, value)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var t2 _goml_Tuple2_bool_string = string_from_utf8(values)
    return t2._1
}

func string_to_ascii_uppercase(self string) string {
    var values *_goml_vec_uint8 = _goml_runtime_core_string_to_bytes(self)
    var t0 int = vec_len__uint8(values)
    var t1 _goml_FnIterator__isize
    var start int = 0
    var current *_goml_ref_int = ref__int(start)
    var t12 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: t0,
    }
    var t13 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t12)
    }
    t1 = _goml_FnIterator_isize_from_fn(t13)
    var for_iter _goml_FnIterator__isize = t1
    var t4_lhs uint8 = 97
    var t4_rhs uint8 = 65
    var t4 uint8 = t4_lhs - t4_rhs
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t10 func() _goml_Option__isize = for_iter.next_fn
        for_next = t10()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t5 int = for_next._p0
            vec_get__uint8(values, t5)
            var t6 uint8 = vec_get__uint8(values, t5)
            var value uint8
            if ascii_is_lowercase(t6) {
                value = t6 - t4
            } else {
                value = t6
            }
            vec_set__uint8(values, t5, value)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var t2 _goml_Tuple2_bool_string = string_from_utf8(values)
    return t2._1
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func string_byte_len(self string) int {
    return _goml_runtime_core_string_len(self)
}

func ascii_is_whitespace(value uint8) bool {
    var t0 bool = value == 9
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = value == 10
    }
    var t2 bool
    if t1 {
        t2 = true
    } else {
        t2 = value == 11
    }
    var t3 bool
    if t2 {
        t3 = true
    } else {
        t3 = value == 12
    }
    var t4 bool
    if t3 {
        t4 = true
    } else {
        t4 = value == 13
    }
    if t4 {
        return true
    } else {
        return value == 32
    }
}

func string_byte_get(self string, index int) uint8 {
    return _goml_runtime_core_string_byte_get(self, index)
}

func string_find_from(value string, expected string, start int) _goml_Option__isize {
    var value_len int = _goml_runtime_core_string_len(value)
    var expected_len int = _goml_runtime_core_string_len(expected)
    var t0 bool = start < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = start > value_len
    }
    if t1 {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    if expected_len == 0 {
        return _goml_Option__isize{
            _p0: start,
            _tag: 1,
        }
    }
    var t4 int = value_len - start
    if expected_len > t4 {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var limit int = value_len - expected_len
    var index int = start
    for index <= limit {
        if string_starts_with_at(value, index, expected) {
            return _goml_Option__isize{
                _p0: index,
                _tag: 1,
            }
        } else {
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        }
    }
    return _goml_Option__isize{
        _tag: 0,
    }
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

func ascii_to_lowercase(value uint8) uint8 {
    var t0 bool
    if value >= 65 {
        t0 = value <= 90
    } else {
        t0 = false
    }
    if t0 {
        var t1_lhs uint8 = 97
        var t1_rhs uint8 = 65
        var t1 uint8 = t1_lhs - t1_rhs
        return value + t1
    } else {
        return value
    }
}

func string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t1 string = t0._1
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = _goml_runtime_core_string_len(t1)
        if index < t3 {
            var t5 _goml_Tuple3_bool_char_int = string_decode_utf8_at(t1, index)
            var t6 bool = t5._0
            var t7 int = t5._2
            if t6 {
                index = index + t7
                continue
            } else {
                return _goml_Tuple2_bool_string{
                    _0: false,
                    _1: "",
                }
            }
        } else {
            break Loop_loop0
        }
    }
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: t1,
    }
}

func string_byte_slice_1(value string, start int, end int) string {
    var t0 bool = string_is_char_boundary_1(value, start)
    var t1 bool
    if t0 {
        t1 = string_is_char_boundary_1(value, end)
    } else {
        t1 = false
    }
    if t1 {
        return _goml_runtime_core_string_byte_slice(value, start, end)
    } else {
        return _goml_runtime_core_string_byte_slice(value, -1, -1)
    }
}

func _goml_FnIterator_isize_from_fn(next_fn func() _goml_Option__isize) _goml_FnIterator__isize {
    return _goml_FnIterator__isize{
        next_fn: next_fn,
    }
}

func _goml_Vec_string_truncate(self *_goml_vec_string, len_ int) struct{} {
    vec_truncate__string(self, len_)
    return struct{}{}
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

func string_is_char_boundary_1(value string, index int) bool {
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t9 int = _goml_runtime_core_string_len(value)
        t1 = index > t9
    }
    if t1 {
        return false
    }
    var t2 int = _goml_runtime_core_string_len(value)
    if index == t2 {
        return true
    } else {
        var t4 uint8 = _goml_runtime_core_string_byte_get(value, index)
        var t5 uint8 = t4 & 192
        return t5 != 128
    }
}

func _goml_FnIterator_char_from_fn(next_fn func() _goml_Option__char) _goml_FnIterator__char {
    return _goml_FnIterator__char{
        next_fn: next_fn,
    }
}

func string_decode_utf8_at(value string, index int) _goml_Tuple3_bool_char_int {
    var length int = string_byte_len(value)
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = index >= length
    }
    if t1 {
        return _goml_Tuple3_bool_char_int{
            _0: false,
            _1: 0,
            _2: 0,
        }
    }
    var t2 uint8 = string_byte_get(value, index)
    var first uint32 = uint32(uint8(t2))
    if first < 128 {
        var width int = 1
        var t4 _goml_Option__char = __goml_builtin_char_from_uint32(first)
        if t4 != _goml_Option__char(0) {
            var t6 rune = rune(uint64(t4) - 1)
            return _goml_Tuple3_bool_char_int{
                _0: true,
                _1: t6,
                _2: width,
            }
        } else {
            return utf8_invalid_decode()
        }
    } else {
        if first < 194 {
            return _goml_Tuple3_bool_char_int{
                _0: false,
                _1: 0,
                _2: 0,
            }
        }
        if first < 224 {
            var t11 int = length - index
            if t11 < 2 {
                return _goml_Tuple3_bool_char_int{
                    _0: false,
                    _1: 0,
                    _2: 0,
                }
            }
            var t13 int = index + 1
            var t14 uint8 = _goml_runtime_core_string_byte_get(value, t13)
            var second uint32 = uint32(uint8(t14))
            var t15 bool
            if second < 128 {
                t15 = true
            } else {
                t15 = second > 191
            }
            if t15 {
                return _goml_Tuple3_bool_char_int{
                    _0: false,
                    _1: 0,
                    _2: 0,
                }
            }
            var t17 uint32 = first & 31
            var t18 uint32 = t17 << 6
            var t19 uint32 = second & 63
            var t20 uint32 = t18 | t19
            var width_1 int = 2
            var t21 _goml_Option__char = __goml_builtin_char_from_uint32(t20)
            if t21 != _goml_Option__char(0) {
                var t23 rune = rune(uint64(t21) - 1)
                return _goml_Tuple3_bool_char_int{
                    _0: true,
                    _1: t23,
                    _2: width_1,
                }
            } else {
                return utf8_invalid_decode()
            }
        } else {
            if first < 240 {
                var t30 int = length - index
                if t30 < 3 {
                    return _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                }
                var t32 int = index + 1
                var t33 uint8 = string_byte_get(value, t32)
                var second_1 uint32 = uint32(uint8(t33))
                var t34 int = index + 2
                var t35 uint8 = string_byte_get(value, t34)
                var third uint32 = uint32(uint8(t35))
                var t36 bool = utf8_invalid_continuation(second_1)
                var t37 bool
                if t36 {
                    t37 = true
                } else {
                    if third < 128 {
                        t37 = true
                    } else {
                        t37 = third > 191
                    }
                }
                var t38 bool
                if t37 {
                    t38 = true
                } else {
                    if first == 224 {
                        t38 = second_1 < 160
                    } else {
                        t38 = false
                    }
                }
                var t39 bool
                if t38 {
                    t39 = true
                } else {
                    if first == 237 {
                        t39 = second_1 >= 160
                    } else {
                        t39 = false
                    }
                }
                if t39 {
                    return _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                }
                var t41 uint32 = first & 15
                var t42 uint32 = t41 << 12
                var t43 uint32 = second_1 & 63
                var t44 uint32 = t43 << 6
                var t45 uint32 = t42 | t44
                var t46 uint32 = third & 63
                var t47 uint32 = t45 | t46
                var width_2 int = 3
                var t48 _goml_Option__char = __goml_builtin_char_from_uint32(t47)
                if t48 != _goml_Option__char(0) {
                    var t50 rune = rune(uint64(t48) - 1)
                    return _goml_Tuple3_bool_char_int{
                        _0: true,
                        _1: t50,
                        _2: width_2,
                    }
                } else {
                    return utf8_invalid_decode()
                }
            } else {
                if first < 245 {
                    var t60 int = length - index
                    if t60 < 4 {
                        return utf8_invalid_decode()
                    }
                    var t62 int = index + 1
                    var t63 uint8 = string_byte_get(value, t62)
                    var second_2 uint32 = uint32(uint8(t63))
                    var t64 int = index + 2
                    var t65 uint8 = string_byte_get(value, t64)
                    var third_1 uint32 = uint32(uint8(t65))
                    var t66 int = index + 3
                    var t67 uint8 = string_byte_get(value, t66)
                    var fourth uint32 = uint32(uint8(t67))
                    var t68 bool = utf8_invalid_continuation(second_2)
                    var t69 bool
                    if t68 {
                        t69 = true
                    } else {
                        t69 = utf8_invalid_continuation(third_1)
                    }
                    var t70 bool
                    if t69 {
                        t70 = true
                    } else {
                        t70 = utf8_invalid_continuation(fourth)
                    }
                    var t71 bool
                    if t70 {
                        t71 = true
                    } else {
                        if first == 240 {
                            t71 = second_2 < 144
                        } else {
                            t71 = false
                        }
                    }
                    var t72 bool
                    if t71 {
                        t72 = true
                    } else {
                        if first == 244 {
                            t72 = second_2 > 143
                        } else {
                            t72 = false
                        }
                    }
                    if t72 {
                        return utf8_invalid_decode()
                    } else {
                        var t74 uint32 = first & 7
                        var t75 uint32 = t74 << 18
                        var t76 uint32 = second_2 & 63
                        var t77 uint32 = t76 << 12
                        var t78 uint32 = t75 | t77
                        var t79 uint32 = third_1 & 63
                        var t80 uint32 = t79 << 6
                        var t81 uint32 = t78 | t80
                        var t82 uint32 = fourth & 63
                        var t83 uint32 = t81 | t82
                        return utf8_valid_decode(t83, 4)
                    }
                } else {
                    return utf8_invalid_decode()
                }
            }
        }
    }
}

func ascii_is_uppercase(value uint8) bool {
    if value >= 65 {
        return value <= 90
    } else {
        return false
    }
}

func ascii_is_lowercase(value uint8) bool {
    if value >= 97 {
        return value <= 122
    } else {
        return false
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

func utf8_invalid_decode() _goml_Tuple3_bool_char_int {
    return _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
}

func utf8_valid_decode(value uint32, width int) _goml_Tuple3_bool_char_int {
    var t1 rune
    var t3 bool = utf8_valid_scalar(value)
    Shared_commute_arm0:
    for {
        if t3 {
            var t4 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
            t1 = t4._1
        } else {
            break Shared_commute_arm0
        }
        return _goml_Tuple3_bool_char_int{
            _0: true,
            _1: t1,
            _2: width,
        }
    }
    return _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
}

func utf8_invalid_continuation(value uint32) bool {
    if value < 128 {
        return true
    } else {
        return value > 191
    }
}

func __goml_builtin_char_from_uint32(value uint32) _goml_Option__char {
    var t0 bool
    if value <= 1114111 {
        var t5 bool = value >= 55296
        var t6 bool
        if t5 {
            t6 = value <= 57343
        } else {
            t6 = false
        }
        t0 = !t6
    } else {
        t0 = false
    }
    if t0 {
        var t1 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
        var t2 rune = t1._1
        return _goml_Option__char(uint64(uint32(t2)) + 1)
    } else {
        return _goml_Option__char(0)
    }
}

func utf8_valid_scalar(value uint32) bool {
    if value <= 1114111 {
        var t1 bool = value >= 55296
        var t2 bool
        if t1 {
            t2 = value <= 57343
        } else {
            t2 = false
        }
        return !t2
    } else {
        return false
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

func closure_string_chars_0_apply(env closure_env_string_chars_0) _goml_Option__char {
    var self string = env.self
    var index *_goml_ref_int = env.index
    var t0 int = ref_get__int(index)
    var t1 _goml_Tuple2_char_int
    var t7 _goml_Tuple3_bool_char_int = string_decode_utf8_at(self, t0)
    var t8 bool = t7._0
    var t9 rune = t7._1
    var t10 int = t7._2
    if t8 {
        var t11 _goml_Tuple2_char_int = _goml_Tuple2_char_int{
            _0: t9,
            _1: t10,
        }
        t1 = t11
    } else {
        return _goml_Option__char(0)
    }
    var t2 rune = t1._0
    var t3 int = t1._1
    var compound_old int = ref_get__int(index)
    var t4 int = compound_old + t3
    ref_set__int(index, t4)
    return _goml_Option__char(uint64(uint32(t2)) + 1)
}

func main() {
    main0()
}
