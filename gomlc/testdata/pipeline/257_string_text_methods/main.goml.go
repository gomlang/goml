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
    var t1 string = "[" + t0
    var t2 string = t1 + "]"
    println__T_string(t2)
    var t3 string = string_trim_start(text)
    var t4 string = "[" + t3
    var t5 string = t4 + "]"
    println__T_string(t5)
    var t6 string = string_trim_end(text)
    var t7 string = "[" + t6
    var t8 string = t7 + "]"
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
    var t67 _goml_Option__isize = string_find(text, expected)
    t24 = t67
    var t25 int = _goml_Option_isize_unwrap_or(t24, -1)
    var t26 string
    var t66 string = __goml_builtin_int_to_string(t25)
    t26 = t66
    var t64 string = _goml_ToString_string_to_string(t26)
    _goml_runtime_core_string_println(t64)
    var t27 bool = string_starts_with_at(text, 2, "Hé")
    var t28 string
    var t63 string = _goml_runtime_core_bool_to_string(t27)
    t28 = t63
    var t61 string = _goml_ToString_string_to_string(t28)
    _goml_runtime_core_string_println(t61)
    var t29 int = string_char_count(text)
    var t30 string
    var t60 string = __goml_builtin_int_to_string(t29)
    t30 = t60
    var t58 string = _goml_ToString_string_to_string(t30)
    _goml_runtime_core_string_println(t58)
    var t31 _goml_Option__string = string_slice_chars(text, 2, 7)
    var t32 string
    var fallback string = "none"
    switch t31._tag {
    case 0:
        t32 = fallback
    case 1:
        var t57 string = t31._p0
        t32 = t57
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
    var t36 string
    var t50 string = _goml_runtime_core_bool_to_string(t35)
    t36 = t50
    var t48 string = _goml_ToString_string_to_string(t36)
    _goml_runtime_core_string_println(t48)
    var t37 bool = string_eq_ignore_ascii_case("ABC", "abc")
    var t38 string
    var t47 string = _goml_runtime_core_bool_to_string(t37)
    t38 = t47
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
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func string_trim(self string) string {
    var t0 string = string_trim_start(self)
    var t1 string = string_trim_end(t0)
    return t1
}

func string_trim_start(self string) string {
    var start int = 0
    Loop_loop0:
    for {
        var t3 int
        var t11 int = _goml_runtime_core_string_len(self)
        t3 = t11
        var t4 bool = start < t3
        var t5 bool
        if t4 {
            var t8 uint8
            var t10 uint8 = _goml_runtime_core_string_byte_get(self, start)
            t8 = t10
            var t9 bool = ascii_is_whitespace(t8)
            t5 = t9
        } else {
            t5 = false
        }
        if t5 {
            var compound_old int = start
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            start = t6
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int
    var t2 int = _goml_runtime_core_string_len(self)
    t0 = t2
    var t1 string = string_byte_slice_1(self, start, t0)
    return t1
}

func string_trim_end(self string) string {
    var end int
    var t9 int = _goml_runtime_core_string_len(self)
    end = t9
    Loop_loop0:
    for {
        var t1 bool = end > 0
        var t2 bool
        if t1 {
            var t5 int = end - 1
            var t6 uint8
            var t8 uint8 = _goml_runtime_core_string_byte_get(self, t5)
            t6 = t8
            var t7 bool = ascii_is_whitespace(t6)
            t2 = t7
        } else {
            t2 = false
        }
        if t2 {
            var compound_old int = end
            var compound_value int = 1
            var t3 int = compound_old - compound_value
            end = t3
            continue
        } else {
            break Loop_loop0
        }
    }
    var start int = 0
    var t0 string = string_byte_slice_1(self, start, end)
    return t0
}

func string_split(self string, separator string) *_goml_vec_string {
    var result *_goml_vec_string
    var t13 *_goml_vec_string = vec_new__string()
    result = t13
    var separator_len int
    var t12 int = _goml_runtime_core_string_len(separator)
    separator_len = t12
    var value_len int
    var t11 int = _goml_runtime_core_string_len(self)
    value_len = t11
    var t0 bool = separator_len == 0
    if t0 {
        vec_push__string(result, self)
        return result
    } else {}
    var start int = 0
    Loop_loop_expr0:
    for {
        var t1 _goml_Option__isize = string_find_from(self, separator, start)
        switch t1._tag {
        case 0:
            var t2 string
            var t4 string = string_byte_slice_1(self, start, value_len)
            t2 = t4
            vec_push__string(result, t2)
            break Loop_loop_expr0
        case 1:
            var t5 int = t1._p0
            var t6 string
            var t9 string = string_byte_slice_1(self, start, t5)
            t6 = t9
            vec_push__string(result, t6)
            var t7 int = t5 + separator_len
            start = t7
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return result
}

func _goml_Vec_string_join(self *_goml_vec_string, separator string) string {
    var t0 int
    var t32 int = vec_len__string(self)
    t0 = t32
    var parts *_goml_vec_string
    var t31 *_goml_vec_string = vec_with_capacity__string(t0)
    parts = t31
    var t1 int
    var t30 int = vec_len__string(self)
    t1 = t30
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
    var t29 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t28)
    t2 = t29
    var for_iter _goml_FnIterator__isize
    for_iter = t2
    Loop_loop0:
    for {
        var for_next_1 _goml_Option__isize
        var t25 func() _goml_Option__isize = for_iter.next_fn
        var t26 _goml_Option__isize = t25()
        for_next_1 = t26
        switch for_next_1._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t21 int = for_next_1._p0
            var t22 string = vec_get__string(self, t21)
            var t23 string
            t23 = t22
            vec_push__string(parts, t23)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var t3 int
    var t20 int = vec_len__string(parts)
    t3 = t20
    var t4 int = t3 * 2
    var result *_goml_vec_string
    var t19 *_goml_vec_string = vec_with_capacity__string(t4)
    result = t19
    var t5 int
    var t18 int = vec_len__string(parts)
    t5 = t18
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
    var t17 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t16)
    t6 = t17
    var for_iter_1 _goml_FnIterator__isize
    for_iter_1 = t6
    Loop_loop1:
    for {
        var for_next _goml_Option__isize
        var t13 func() _goml_Option__isize = for_iter_1.next_fn
        var t14 _goml_Option__isize = t13()
        for_next = t14
        switch for_next._tag {
        case 0:
            break Loop_loop1
        case 1:
            var t8 int = for_next._p0
            var t9 bool = t8 > 0
            if t9 {
                vec_push__string(result, separator)
            } else {}
            var t10 string = vec_get__string(parts, t8)
            vec_push__string(result, t10)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var t7 string = __goml_builtin_string_concat(result)
    return t7
}

func string_split_once(self string, separator string) _goml_Option__tuple_string_and_string {
    var separator_len int
    var t12 int = _goml_runtime_core_string_len(separator)
    separator_len = t12
    var value_len int
    var t11 int = _goml_runtime_core_string_len(self)
    value_len = t11
    var t0 bool = separator_len == 0
    if t0 {
        return _goml_Option__tuple_string_and_string{
            _tag: 0,
        }
    } else {
        var t1 _goml_Option__isize
        var t10 _goml_Option__isize = string_find_from(self, separator, 0)
        t1 = t10
        switch t1._tag {
        case 0:
            return _goml_Option__tuple_string_and_string{
                _tag: 0,
            }
        case 1:
            var t2 int = t1._p0
            var t3 string
            var start int = 0
            var t9 string = string_byte_slice_1(self, start, t2)
            t3 = t9
            var t4 int = t2 + separator_len
            var t5 string
            var t8 string = string_byte_slice_1(self, t4, value_len)
            t5 = t8
            var t6 _goml_Tuple2_string_string = _goml_Tuple2_string_string{
                _0: t3,
                _1: t5,
            }
            var t7 _goml_Option__tuple_string_and_string = _goml_Option__tuple_string_and_string{
                _p0: t6,
                _tag: 1,
            }
            return t7
        default:
            panic("non-exhaustive match")
        }
    }
}

func _goml_Option_string_string_unwrap_or(self _goml_Option__tuple_string_and_string, fallback _goml_Tuple2_string_string) _goml_Tuple2_string_string {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        var t0 _goml_Tuple2_string_string = self._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func string_lines(self string) *_goml_vec_string {
    var result *_goml_vec_string = string_split(self, "\n")
    var t0 bool
    var t36 int = vec_len__string(result)
    var t37 bool = t36 == 0
    t0 = t37
    var t1 bool = !t0
    var t2 bool
    if t1 {
        var t31 int
        var t35 int = vec_len__string(result)
        t31 = t35
        var t32 int = t31 - 1
        var t33 string = vec_get__string(result, t32)
        var t34 bool = t33 == ""
        t2 = t34
    } else {
        t2 = false
    }
    if t2 {
        var len_ int = _goml_Vec_string_len(result)
        var t27 bool = len_ == 0
        if t27 {} else {
            var t28 int = len_ - 1
            vec_get__string(result, t28)
            var t29 int = len_ - 1
            _goml_Vec_string_truncate(result, t29)
        }
    } else {}
    var t3 int
    var t26 int = vec_len__string(result)
    t3 = t26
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
    var t25 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t24)
    t4 = t25
    var for_iter _goml_FnIterator__isize
    for_iter = t4
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t21 func() _goml_Option__isize = for_iter.next_fn
        var t22 _goml_Option__isize = t21()
        for_next = t22
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t5 int = for_next._p0
            var line string = vec_get__string(result, t5)
            var t6 int
            var t20 int = _goml_runtime_core_string_len(line)
            t6 = t20
            var t7 bool = t6 > 0
            var t8 bool
            if t7 {
                var t14 int
                var t19 int = _goml_runtime_core_string_len(line)
                t14 = t19
                var t15 int = t14 - 1
                var t16 uint8
                var t18 uint8 = _goml_runtime_core_string_byte_get(line, t15)
                t16 = t18
                var t17 bool = t16 == 13
                t8 = t17
            } else {
                t8 = false
            }
            if t8 {
                vec_get__string(result, t5)
                var t9 int
                var t13 int = _goml_runtime_core_string_len(line)
                t9 = t13
                var t10 int = t9 - 1
                var value_1 string
                var start int = 0
                var t12 string = string_byte_slice_1(line, start, t10)
                value_1 = t12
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
    var t0 int = vec_len__string(self)
    return t0
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func string_find(self string, expected string) _goml_Option__isize {
    var t0 _goml_Option__isize = string_find_from(self, expected, 0)
    return t0
}

func _goml_Option_isize_unwrap_or(self _goml_Option__isize, fallback int) int {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        var t0 int = self._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func string_rfind(self string, expected string) _goml_Option__isize {
    var value_len int
    var t7 int = _goml_runtime_core_string_len(self)
    value_len = t7
    var expected_len int
    var t6 int = _goml_runtime_core_string_len(expected)
    expected_len = t6
    var t0 bool = expected_len > value_len
    if t0 {
        return _goml_Option__isize{
            _tag: 0,
        }
    } else {
        var start int = value_len - expected_len
        Loop_loop0:
        for {
            var t1 bool = start >= 0
            if t1 {
                var t2 bool = string_starts_with_at(self, start, expected)
                if t2 {
                    var t3 _goml_Option__isize = _goml_Option__isize{
                        _p0: start,
                        _tag: 1,
                    }
                    return t3
                } else {
                    var compound_old int = start
                    var compound_value int = 1
                    var t4 int = compound_old - compound_value
                    start = t4
                    continue
                }
            } else {
                break Loop_loop0
            }
        }
        return _goml_Option__isize{
            _tag: 0,
        }
    }
}

func string_starts_with_at(self string, start int, prefix string) bool {
    var value_len int
    var t14 int = _goml_runtime_core_string_len(self)
    value_len = t14
    var prefix_len int
    var t13 int = _goml_runtime_core_string_len(prefix)
    prefix_len = t13
    var t0 bool = start < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t12 bool = start > value_len
        t1 = t12
    }
    var t2 bool
    if t1 {
        t2 = true
    } else {
        var t10 int = value_len - start
        var t11 bool = prefix_len > t10
        t2 = t11
    }
    if t2 {
        return false
    } else {
        var end int = start + prefix_len
        var t3 bool
        var t9 bool = string_is_char_boundary_1(self, start)
        t3 = t9
        var t4 bool
        if t3 {
            var t8 bool = string_is_char_boundary_1(self, end)
            t4 = t8
        } else {
            t4 = false
        }
        if t4 {
            var t5 string
            var t7 string = string_byte_slice_1(self, start, end)
            t5 = t7
            var t6 bool = t5 == prefix
            return t6
        } else {
            return false
        }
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
    var t7 _goml_FnIterator__char = _goml_FnIterator_char_from_fn(t6)
    t0 = t7
    var for_iter _goml_FnIterator__char
    for_iter = t0
    Loop_loop0:
    for {
        var for_next _goml_Option__char
        var t3 func() _goml_Option__char = for_iter.next_fn
        var t4 _goml_Option__char = t3()
        for_next = t4
        switch for_next != _goml_Option__char(0) {
        case false:
            break Loop_loop0
        case true:
            var compound_old int = count
            var compound_value int = 1
            var t1 int = compound_old + compound_value
            count = t1
            continue
        default:
            panic("non-exhaustive match")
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
        var t29 bool = end < start
        t1 = t29
    }
    var t2 bool
    if t1 {
        t2 = true
    } else {
        var t26 int
        var t28 int = _goml_runtime_core_string_len(self)
        t26 = t28
        var t27 bool = end > t26
        t2 = t27
    }
    if t2 {
        return _goml_Option__string{
            _tag: 0,
        }
    } else {}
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
    var t25 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t24)
    t3 = t25
    var for_iter _goml_FnIterator__isize
    for_iter = t3
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t21 func() _goml_Option__isize = for_iter.next_fn
        var t22 _goml_Option__isize = t21()
        for_next = t22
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
                var compound_old int = offset
                var t13 int = compound_old + t12
                offset = t13
            default:
                panic("non-exhaustive match")
            }
            var t9 int = t7 + 1
            var t10 bool = t9 == start
            if t10 {
                start_byte = offset
                continue
            } else {
                continue
            }
        default:
            panic("non-exhaustive match")
        }
    }
    var t4 string
    var t6 string = string_byte_slice_1(self, start_byte, offset)
    t4 = t6
    var t5 _goml_Option__string = _goml_Option__string{
        _p0: t4,
        _tag: 1,
    }
    return t5
}

func string_replace(self string, expected string, replacement string) string {
    var t0 int
    var t18 int = _goml_runtime_core_string_len(expected)
    t0 = t18
    var t1 bool = t0 == 0
    if t1 {
        return self
    } else {
        var parts *_goml_vec_string
        var t17 *_goml_vec_string = vec_new__string()
        parts = t17
        var start int = 0
        Loop_loop_expr0:
        for {
            var t3 _goml_Option__isize = string_find_from(self, expected, start)
            switch t3._tag {
            case 0:
                var t4 int
                var t8 int = _goml_runtime_core_string_len(self)
                t4 = t8
                var t5 string
                var t7 string = string_byte_slice_1(self, start, t4)
                t5 = t7
                vec_push__string(parts, t5)
                break Loop_loop_expr0
            case 1:
                var t9 int = t3._p0
                var t10 string
                var t16 string = string_byte_slice_1(self, start, t9)
                t10 = t16
                vec_push__string(parts, t10)
                vec_push__string(parts, replacement)
                var t11 int
                var t13 int = _goml_runtime_core_string_len(expected)
                t11 = t13
                var t12 int = t9 + t11
                start = t12
                continue
            default:
                panic("non-exhaustive match")
            }
        }
        var t2 string = __goml_builtin_string_concat(parts)
        return t2
    }
}

func string_repeat(self string, count int) string {
    var t0 bool = count <= 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t11 int
        var t13 int = _goml_runtime_core_string_len(self)
        t11 = t13
        var t12 bool = t11 == 0
        t1 = t12
    }
    if t1 {
        return ""
    } else {
        var parts *_goml_vec_string
        var t10 *_goml_vec_string = vec_with_capacity__string(count)
        parts = t10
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
        var t9 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t8)
        t2 = t9
        var for_iter _goml_FnIterator__isize
        for_iter = t2
        Loop_loop0:
        for {
            var for_next _goml_Option__isize
            var t5 func() _goml_Option__isize = for_iter.next_fn
            var t6 _goml_Option__isize = t5()
            for_next = t6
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
        var t3 string = __goml_builtin_string_concat(parts)
        return t3
    }
}

func string_is_ascii(self string) bool {
    var t0 int
    var t11 int = _goml_runtime_core_string_len(self)
    t0 = t11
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
    var t10 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t9)
    t1 = t10
    var for_iter _goml_FnIterator__isize
    for_iter = t1
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t6 func() _goml_Option__isize = for_iter.next_fn
        var t7 _goml_Option__isize = t6()
        for_next = t7
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t2 int = for_next._p0
            var t3 uint8
            var t5 uint8 = _goml_runtime_core_string_byte_get(self, t2)
            t3 = t5
            var t4 bool = t3 > 127
            if t4 {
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
    var t0 int
    var t22 int = _goml_runtime_core_string_len(self)
    t0 = t22
    var t1 int
    var t21 int = _goml_runtime_core_string_len(other)
    t1 = t21
    var t2 bool = t0 != t1
    if t2 {
        return false
    } else {
        var t3 int
        var t20 int = _goml_runtime_core_string_len(self)
        t3 = t20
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
        var t19 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t18)
        t4 = t19
        var for_iter _goml_FnIterator__isize
        for_iter = t4
        Loop_loop0:
        for {
            var for_next _goml_Option__isize
            var t15 func() _goml_Option__isize = for_iter.next_fn
            var t16 _goml_Option__isize = t15()
            for_next = t16
            switch for_next._tag {
            case 0:
                break Loop_loop0
            case 1:
                var t5 int = for_next._p0
                var t6 uint8
                var t14 uint8 = _goml_runtime_core_string_byte_get(self, t5)
                t6 = t14
                var t7 uint8
                var t13 uint8 = _goml_runtime_core_string_byte_get(other, t5)
                t7 = t13
                var t8 bool
                var t10 uint8 = ascii_to_lowercase(t6)
                var t11 uint8 = ascii_to_lowercase(t7)
                var t12 bool = t10 == t11
                t8 = t12
                var t9 bool = !t8
                if t9 {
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
}

func string_to_ascii_lowercase(self string) string {
    var values *_goml_vec_uint8
    var t16 *_goml_vec_uint8 = _goml_runtime_core_string_to_bytes(self)
    values = t16
    var t0 int
    var t15 int = vec_len__uint8(values)
    t0 = t15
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
    var t14 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t13)
    t1 = t14
    var for_iter _goml_FnIterator__isize
    for_iter = t1
    var t4_lhs uint8 = 97
    var t4_rhs uint8 = 65
    var t4 uint8 = t4_lhs - t4_rhs
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t10 func() _goml_Option__isize = for_iter.next_fn
        var t11 _goml_Option__isize = t10()
        for_next = t11
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t5 int = for_next._p0
            vec_get__uint8(values, t5)
            var t6 uint8 = vec_get__uint8(values, t5)
            var value uint8
            var t8 bool = ascii_is_uppercase(t6)
            if t8 {
                var t9 uint8 = t6 + t4
                value = t9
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
    var t3 string = t2._1
    return t3
}

func string_to_ascii_uppercase(self string) string {
    var values *_goml_vec_uint8
    var t16 *_goml_vec_uint8 = _goml_runtime_core_string_to_bytes(self)
    values = t16
    var t0 int
    var t15 int = vec_len__uint8(values)
    t0 = t15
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
    var t14 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t13)
    t1 = t14
    var for_iter _goml_FnIterator__isize
    for_iter = t1
    var t4_lhs uint8 = 97
    var t4_rhs uint8 = 65
    var t4 uint8 = t4_lhs - t4_rhs
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t10 func() _goml_Option__isize = for_iter.next_fn
        var t11 _goml_Option__isize = t10()
        for_next = t11
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t5 int = for_next._p0
            vec_get__uint8(values, t5)
            var t6 uint8 = vec_get__uint8(values, t5)
            var value uint8
            var t8 bool = ascii_is_lowercase(t6)
            if t8 {
                var t9 uint8 = t6 - t4
                value = t9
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
    var t3 string = t2._1
    return t3
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func string_byte_len(self string) int {
    var t0 int = _goml_runtime_core_string_len(self)
    return t0
}

func ascii_is_whitespace(value uint8) bool {
    var t0 bool = value == 9
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t9 bool = value == 10
        t1 = t9
    }
    var t2 bool
    if t1 {
        t2 = true
    } else {
        var t8 bool = value == 11
        t2 = t8
    }
    var t3 bool
    if t2 {
        t3 = true
    } else {
        var t7 bool = value == 12
        t3 = t7
    }
    var t4 bool
    if t3 {
        t4 = true
    } else {
        var t6 bool = value == 13
        t4 = t6
    }
    if t4 {
        return true
    } else {
        var t5 bool = value == 32
        return t5
    }
}

func string_byte_get(self string, index int) uint8 {
    var t0 uint8 = _goml_runtime_core_string_byte_get(self, index)
    return t0
}

func string_find_from(value string, expected string, start int) _goml_Option__isize {
    var value_len int
    var t13 int = _goml_runtime_core_string_len(value)
    value_len = t13
    var expected_len int
    var t12 int = _goml_runtime_core_string_len(expected)
    expected_len = t12
    var t0 bool = start < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t11 bool = start > value_len
        t1 = t11
    }
    if t1 {
        return _goml_Option__isize{
            _tag: 0,
        }
    } else {
        var t2 bool = expected_len == 0
        if t2 {
            var t3 _goml_Option__isize = _goml_Option__isize{
                _p0: start,
                _tag: 1,
            }
            return t3
        } else {
            var t4 int = value_len - start
            var t5 bool = expected_len > t4
            if t5 {
                return _goml_Option__isize{
                    _tag: 0,
                }
            } else {
                var limit int = value_len - expected_len
                var index int = start
                Loop_loop0:
                for {
                    var t6 bool = index <= limit
                    if t6 {
                        var t7 bool = string_starts_with_at(value, index, expected)
                        if t7 {
                            var t8 _goml_Option__isize = _goml_Option__isize{
                                _p0: index,
                                _tag: 1,
                            }
                            return t8
                        } else {
                            var compound_old int = index
                            var compound_value int = 1
                            var t9 int = compound_old + compound_value
                            index = t9
                            continue
                        }
                    } else {
                        break Loop_loop0
                    }
                }
                return _goml_Option__isize{
                    _tag: 0,
                }
            }
        }
    }
}

func __goml_builtin_string_concat(values *_goml_vec_string) string {
    var length int = 0
    var value_index int = 0
    Loop_loop0:
    for {
        var t15 int
        var t23 int = vec_len__string(values)
        t15 = t23
        var t16 bool = value_index < t15
        if t16 {
            var compound_old_2 int = length
            var t17 string = vec_get__string(values, value_index)
            var compound_value_2 int
            var t22 int = _goml_runtime_core_string_len(t17)
            compound_value_2 = t22
            var t18 int = compound_old_2 + compound_value_2
            length = t18
            var compound_old_3 int = value_index
            var compound_value_3 int = 1
            var t20 int = compound_old_3 + compound_value_3
            value_index = t20
            continue
        } else {
            break Loop_loop0
        }
    }
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(length)
    value_index = 0
    Loop_loop1:
    for {
        var t2 int
        var t14 int = vec_len__string(values)
        t2 = t14
        var t3 bool = value_index < t2
        if t3 {
            var value string = vec_get__string(values, value_index)
            var byte_index int = 0
            Loop_loop2:
            for {
                var t6 int
                var t13 int = _goml_runtime_core_string_len(value)
                t6 = t13
                var t7 bool = byte_index < t6
                if t7 {
                    var t8 uint8
                    var t12 uint8 = _goml_runtime_core_string_byte_get(value, byte_index)
                    t8 = t12
                    vec_push__uint8(bytes, t8)
                    var compound_old_1 int = byte_index
                    var compound_value_1 int = 1
                    var t9 int = compound_old_1 + compound_value_1
                    byte_index = t9
                    continue
                } else {
                    break Loop_loop2
                }
            }
            var compound_old int = value_index
            var compound_value int = 1
            var t4 int = compound_old + compound_value
            value_index = t4
            continue
        } else {
            break Loop_loop1
        }
    }
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t1 string = t0._1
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

func ascii_to_lowercase(value uint8) uint8 {
    var t0 bool
    var t3 bool = value >= 65
    if t3 {
        var t4 bool = value <= 90
        t0 = t4
    } else {
        t0 = false
    }
    if t0 {
        var t1_lhs uint8 = 97
        var t1_rhs uint8 = 65
        var t1 uint8 = t1_lhs - t1_rhs
        var t2 uint8 = value + t1
        return t2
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
        var t3 int
        var t11 int = _goml_runtime_core_string_len(t1)
        t3 = t11
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_Tuple3_bool_char_int = string_decode_utf8_at(t1, index)
            var t6 bool = t5._0
            var t7 int = t5._2
            if t6 {
                var compound_old int = index
                var t8 int = compound_old + t7
                index = t8
                continue
            } else {
                var t10 _goml_Tuple2_bool_string = _goml_Tuple2_bool_string{
                    _0: false,
                    _1: "",
                }
                return t10
            }
        } else {
            break Loop_loop0
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_Tuple2_bool_string{
        _0: true,
        _1: t1,
    }
    return t2
}

func string_byte_slice_1(value string, start int, end int) string {
    var t0 bool = string_is_char_boundary_1(value, start)
    var t1 bool
    if t0 {
        var t4 bool = string_is_char_boundary_1(value, end)
        t1 = t4
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_string_byte_slice(value, start, end)
        return t2
    } else {
        var t3 string = _goml_runtime_core_string_byte_slice(value, -1, -1)
        return t3
    }
}

func _goml_FnIterator_isize_from_fn(next_fn func() _goml_Option__isize) _goml_FnIterator__isize {
    var t0 _goml_FnIterator__isize = _goml_FnIterator__isize{
        next_fn: next_fn,
    }
    return t0
}

func _goml_Vec_string_truncate(self *_goml_vec_string, len_ int) struct{} {
    vec_truncate__string(self, len_)
    return struct{}{}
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

func string_is_char_boundary_1(value string, index int) bool {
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

func _goml_FnIterator_char_from_fn(next_fn func() _goml_Option__char) _goml_FnIterator__char {
    var t0 _goml_FnIterator__char = _goml_FnIterator__char{
        next_fn: next_fn,
    }
    return t0
}

func string_decode_utf8_at(value string, index int) _goml_Tuple3_bool_char_int {
    var length int = string_byte_len(value)
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t94 bool = index >= length
        t1 = t94
    }
    if t1 {
        var t93 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
            _0: false,
            _1: 0,
            _2: 0,
        }
        return t93
    } else {}
    var t2 uint8 = string_byte_get(value, index)
    var first uint32 = uint32(uint8(t2))
    var t3 bool = first < 128
    if t3 {
        var width int = 1
        var t4 _goml_Option__char = __goml_builtin_char_from_uint32(first)
        switch t4 != _goml_Option__char(0) {
        case false:
            var t5 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
            return t5
        case true:
            var t6 rune = rune(uint64(t4) - 1)
            var t7 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                _0: true,
                _1: t6,
                _2: width,
            }
            return t7
        default:
            panic("non-exhaustive match")
        }
    } else {
        var t8 bool = first < 194
        if t8 {
            var t9 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                _0: false,
                _1: 0,
                _2: 0,
            }
            return t9
        } else {
            var t10 bool = first < 224
            if t10 {
                var t11 int = length - index
                var t12 bool = t11 < 2
                if t12 {
                    var t28 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                    return t28
                } else {}
                var t13 int = index + 1
                var t14 uint8
                var t27 uint8 = _goml_runtime_core_string_byte_get(value, t13)
                t14 = t27
                var second uint32 = uint32(uint8(t14))
                var t15 bool
                var t25 bool = second < 128
                if t25 {
                    t15 = true
                } else {
                    var t26 bool = second > 191
                    t15 = t26
                }
                if t15 {
                    var t16 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                    return t16
                } else {
                    var t17 uint32 = first & 31
                    var t18 uint32 = t17 << 6
                    var t19 uint32 = second & 63
                    var t20 uint32 = t18 | t19
                    var width_1 int = 2
                    var t21 _goml_Option__char = __goml_builtin_char_from_uint32(t20)
                    switch t21 != _goml_Option__char(0) {
                    case false:
                        var t22 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                        return t22
                    case true:
                        var t23 rune = rune(uint64(t21) - 1)
                        var t24 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                            _0: true,
                            _1: t23,
                            _2: width_1,
                        }
                        return t24
                    default:
                        panic("non-exhaustive match")
                    }
                }
            } else {
                var t29 bool = first < 240
                if t29 {
                    var t30 int = length - index
                    var t31 bool = t30 < 3
                    if t31 {
                        var t58 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                            _0: false,
                            _1: 0,
                            _2: 0,
                        }
                        return t58
                    } else {}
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
                        var t56 bool = third < 128
                        if t56 {
                            t37 = true
                        } else {
                            var t57 bool = third > 191
                            t37 = t57
                        }
                    }
                    var t38 bool
                    if t37 {
                        t38 = true
                    } else {
                        var t54 bool = first == 224
                        if t54 {
                            var t55 bool = second_1 < 160
                            t38 = t55
                        } else {
                            t38 = false
                        }
                    }
                    var t39 bool
                    if t38 {
                        t39 = true
                    } else {
                        var t52 bool = first == 237
                        if t52 {
                            var t53 bool = second_1 >= 160
                            t39 = t53
                        } else {
                            t39 = false
                        }
                    }
                    if t39 {
                        var t40 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                            _0: false,
                            _1: 0,
                            _2: 0,
                        }
                        return t40
                    } else {
                        var t41 uint32 = first & 15
                        var t42 uint32 = t41 << 12
                        var t43 uint32 = second_1 & 63
                        var t44 uint32 = t43 << 6
                        var t45 uint32 = t42 | t44
                        var t46 uint32 = third & 63
                        var t47 uint32 = t45 | t46
                        var width_2 int = 3
                        var t48 _goml_Option__char = __goml_builtin_char_from_uint32(t47)
                        switch t48 != _goml_Option__char(0) {
                        case false:
                            var t49 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                            return t49
                        case true:
                            var t50 rune = rune(uint64(t48) - 1)
                            var t51 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                                _0: true,
                                _1: t50,
                                _2: width_2,
                            }
                            return t51
                        default:
                            panic("non-exhaustive match")
                        }
                    }
                } else {
                    var t59 bool = first < 245
                    if t59 {
                        var t60 int = length - index
                        var t61 bool = t60 < 4
                        if t61 {
                            var t91 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                            return t91
                        } else {}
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
                            var t90 bool = utf8_invalid_continuation(third_1)
                            t69 = t90
                        }
                        var t70 bool
                        if t69 {
                            t70 = true
                        } else {
                            var t89 bool = utf8_invalid_continuation(fourth)
                            t70 = t89
                        }
                        var t71 bool
                        if t70 {
                            t71 = true
                        } else {
                            var t87 bool = first == 240
                            if t87 {
                                var t88 bool = second_2 < 144
                                t71 = t88
                            } else {
                                t71 = false
                            }
                        }
                        var t72 bool
                        if t71 {
                            t72 = true
                        } else {
                            var t85 bool = first == 244
                            if t85 {
                                var t86 bool = second_2 > 143
                                t72 = t86
                            } else {
                                t72 = false
                            }
                        }
                        if t72 {
                            var t73 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                            return t73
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
                            var t84 _goml_Tuple3_bool_char_int = utf8_valid_decode(t83, 4)
                            return t84
                        }
                    } else {
                        var t92 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                        return t92
                    }
                }
            }
        }
    }
}

func ascii_is_uppercase(value uint8) bool {
    var t0 bool = value >= 65
    if t0 {
        var t1 bool = value <= 90
        return t1
    } else {
        return false
    }
}

func ascii_is_lowercase(value uint8) bool {
    var t0 bool = value >= 97
    if t0 {
        var t1 bool = value <= 122
        return t1
    } else {
        return false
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

func utf8_invalid_decode() _goml_Tuple3_bool_char_int {
    var t0 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
    return t0
}

func utf8_valid_decode(value uint32, width int) _goml_Tuple3_bool_char_int {
    var t1 rune
    var t3 bool = utf8_valid_scalar(value)
    Shared_commute_arm0:
    for {
        Shared_commute_arm1:
        for {
            if t3 {
                var t4 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
                var t5 rune = t4._1
                t1 = t5
                break Shared_commute_arm1
            } else {
                break Shared_commute_arm0
            }
        }
        var t2 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
            _0: true,
            _1: t1,
            _2: width,
        }
        return t2
    }
    var t0 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
    return t0
}

func utf8_invalid_continuation(value uint32) bool {
    var t0 bool = value < 128
    if t0 {
        return true
    } else {
        var t1 bool = value > 191
        return t1
    }
}

func __goml_builtin_char_from_uint32(value uint32) _goml_Option__char {
    var t0 bool
    var t4 bool = value <= 1114111
    if t4 {
        var t5 bool = value >= 55296
        var t6 bool
        if t5 {
            var t8 bool = value <= 57343
            t6 = t8
        } else {
            t6 = false
        }
        var t7 bool = !t6
        t0 = t7
    } else {
        t0 = false
    }
    if t0 {
        var t1 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
        var t2 rune = t1._1
        var t3 _goml_Option__char = _goml_Option__char(uint64(uint32(t2)) + 1)
        return t3
    } else {
        return _goml_Option__char(0)
    }
}

func utf8_valid_scalar(value uint32) bool {
    var t0 bool = value <= 1114111
    if t0 {
        var t1 bool = value >= 55296
        var t2 bool
        if t1 {
            var t4 bool = value <= 57343
            t2 = t4
        } else {
            t2 = false
        }
        var t3 bool = !t2
        return t3
    } else {
        return false
    }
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
    var t6 _goml_Option__char = _goml_Option__char(uint64(uint32(t2)) + 1)
    return t6
}

func main() {
    main0()
}
