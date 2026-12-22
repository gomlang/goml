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

type _goml_vec_int32 struct {
    items []int32
}

func vec_new__int32() *_goml_vec_int32 {
    return &_goml_vec_int32{
        items: nil,
    }
}

func vec_get__int32(vec *_goml_vec_int32, index int) int32 {
    return vec.items[index]
}

func vec_len__int32(vec *_goml_vec_int32) int {
    return int(len(vec.items))
}

type _goml_vec_Option__i32 struct {
    items []_goml_Option__i32
}

func vec_get__Option__i32(vec *_goml_vec_Option__i32, index int) _goml_Option__i32 {
    return vec.items[index]
}

func vec_len__Option__i32(vec *_goml_vec_Option__i32) int {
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

type _goml_ref_Tree struct {
    value _goml_Tree
}

func ref__Tree(value _goml_Tree) *_goml_ref_Tree {
    return &_goml_ref_Tree{
        value: value,
    }
}

func ref_get__Tree(reference *_goml_ref_Tree) _goml_Tree {
    return reference.value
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

type _goml_ref_Term__i32 struct {
    value _goml_Term__i32
}

func ref__Term__i32(value _goml_Term__i32) *_goml_ref_Term__i32 {
    return &_goml_ref_Term__i32{
        value: value,
    }
}

func ref_get__Term__i32(reference *_goml_ref_Term__i32) _goml_Term__i32 {
    return reference.value
}

type _goml_ref_Term__bool struct {
    value _goml_Term__bool
}

func ref__Term__bool(value _goml_Term__bool) *_goml_ref_Term__bool {
    return &_goml_ref_Term__bool{
        value: value,
    }
}

func ref_get__Term__bool(reference *_goml_ref_Term__bool) _goml_Term__bool {
    return reference.value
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

type closure_env_closure_f_0 struct {
    x int32
    limit int32
}

type closure_env_closure_0 struct {
    limit int32
}

type closure_env_mutate_bump_0 struct {
    count *_goml_ref_int32
}

type _goml_Ordering uint8

type _goml_Tree struct {
    _p1 *_goml_ref_Tree
    _p2 *_goml_ref_Tree
    _p0 int32
    _tag uint8
}

type _goml_Option__i32 uint64

type _goml_Option__Option__i32 struct {
    _p0 _goml_Option__i32
    _tag uint8
}

type _goml_Term__i32 struct {
    _p0 int32
    _tag uint8
}

type _goml_Term__bool struct {
    _p0 bool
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

type _goml_Term__tuple_i32_and_i32 struct {
    _p0 *_goml_ref_Term__i32
    _p1 *_goml_ref_Term__i32
    _tag uint8
}

type _goml_Term__tuple_i32_and_bool struct {
    _p0 *_goml_ref_Term__i32
    _p1 *_goml_ref_Term__bool
    _tag uint8
}

var _goml_CLASSES [7]int32 = [7]int32{1, 2, 3, 4, 5, 6, 3}

func vec_from_array__2_int32(values [2]int32) *_goml_vec_int32 {
    var storage struct {
        vector _goml_vec_int32
        values [2]int32
    }
    storage.values = values
    storage.vector.items = storage.values[0:len(storage.values)]
    return &storage.vector
}

func order(value *_goml_vec_int32, a _goml_Option__i32, b _goml_Option__i32) int32 {
    var length_3 int = vec_len__int32(value)
    if length_3 >= 1 {
        var first_1 int32 = vec_get__int32(value, 0)
        var match_2 _goml_Option__i32
        var name_3 string = "a"
        var t23 string = "eval " + name_3
        println__T_string(t23)
        match_2 = a
        if match_2 != _goml_Option__i32(0) {
            var t14 int32 = int32(int64(uint64(match_2) - 1) - 2147483648)
            var match_3 _goml_Option__i32
            var name_2 string = "b"
            var t20 string = "eval " + name_2
            println__T_string(t20)
            match_3 = b
            if match_3 != _goml_Option__i32(0) {
                var t15 int32 = int32(int64(uint64(match_3) - 1) - 2147483648)
                if t14 < t15 {
                    var t17 int32 = first_1 + t14
                    return t17 + t15
                }
            }
        }
    }
    var length_2 int = vec_len__int32(value)
    if length_2 == 0 || length_2 == 1 {
        var match_1 _goml_Option__i32
        var name_1 string = "c"
        var t11 string = "eval " + name_1
        println__T_string(t11)
        match_1 = a
        if match_1 == _goml_Option__i32(0) {
            return -1
        }
    }
    var length_1 int = vec_len__int32(value)
    if length_1 >= 2 {
        var second int32 = vec_get__int32(value, 1)
        var first int32 = vec_get__int32(value, 0)
        if first < second {
            var match _goml_Option__i32
            var name string = "d"
            var t8 string = "eval " + name
            println__T_string(t8)
            match = b
            if match != _goml_Option__i32(0) {
                var t4 int32 = int32(int64(uint64(match) - 1) - 2147483648)
                var t5 int32 = t4 * 100
                return t5 + second
            }
        }
    }
    var length int = vec_len__int32(value)
    if length >= 1 {
        var t1 int = length - 1
        return vec_get__int32(value, t1)
    } else {
        return 0
    }
}

func sum(value _goml_Tree) int32 {
    switch value._tag {
    case 0:
        return value._p0
    case 1:
        var t1 *_goml_ref_Tree = value._p1
        var t2 *_goml_ref_Tree = value._p2
        var match _goml_Tree = ref_get__Tree(t1)
        if match._tag != 0 {
            var t3 _goml_Tree = ref_get__Tree(t1)
            var t4 int32 = sum(t3)
            var t5 _goml_Tree = ref_get__Tree(t2)
            var t6 int32 = sum(t5)
            return t4 + t6
        }
        var t10 int32 = match._p0
        var match_1 _goml_Tree = ref_get__Tree(t2)
        if match_1._tag == 0 {
            var t11 int32 = match_1._p0
            return t10 + t11
        } else {
            var t3 _goml_Tree = ref_get__Tree(t1)
            var t4 int32 = sum(t3)
            var t5 _goml_Tree = ref_get__Tree(t2)
            var t6 int32 = sum(t5)
            return t4 + t6
        }
    default:
        panic("non-exhaustive match")
    }
}

func shared(a _goml_Option__i32, b _goml_Option__i32, c _goml_Option__i32) string {
    var p int32
    Shared_j0:
    for {
        if a != _goml_Option__i32(0) {
            var t12 int32 = int32(int64(uint64(a) - 1) - 2147483648)
            Shared_j2:
            for {
                if c == _goml_Option__i32(0) {
                    break Shared_j2
                }
                var t17 int32 = int32(int64(uint64(c) - 1) - 2147483648)
                if t12 == t17 {
                    p = t12
                    break Shared_j0
                } else {
                    break Shared_j2
                }
            }
            if b != _goml_Option__i32(0) {
                return "none"
            } else {
                var t13 string = "left "
                var t14 string = __goml_builtin_int32_to_string(t12)
                return t13 + t14
            }
        } else {
            if b != _goml_Option__i32(0) {
                var t5 int32 = int32(int64(uint64(b) - 1) - 2147483648)
                Shared_j1:
                for {
                    if c == _goml_Option__i32(0) {
                        break Shared_j1
                    }
                    var t10 int32 = int32(int64(uint64(c) - 1) - 2147483648)
                    if t5 == t10 {
                        p = t5
                        break Shared_j0
                    } else {
                        break Shared_j1
                    }
                }
                var t6 string = "right "
                var t7 string = __goml_builtin_int32_to_string(t5)
                return t6 + t7
            } else {
                return "none"
            }
        }
    }
    var t0 string = "both "
    var t1 string = __goml_builtin_int32_to_string(p)
    var text string = t0 + t1
    return text + "!" + text
}

func nested(value _goml_Option__Option__i32) int32 {
    switch value._tag {
    case 0:
        return 0
    case 1:
        var t0 _goml_Option__i32 = value._p0
        var t2 _goml_Option__i32
        if t0 != _goml_Option__i32(0) {
            var t4 int32 = int32(int64(uint64(t0) - 1) - 2147483648)
            if t4 >= 1 {
                var t6 int32 = t4 * 2
                t2 = _goml_Option__i32(uint64(int64(t6) + 2147483648) + 1)
            } else {
                t2 = _goml_Option__i32(0)
            }
        } else {
            t2 = _goml_Option__i32(0)
        }
        if t2 != _goml_Option__i32(0) {
            return int32(int64(uint64(t2) - 1) - 2147483648)
        }
        if t0 != _goml_Option__i32(0) {
            return int32(int64(uint64(t0) - 1) - 2147483648)
        } else {
            return -100
        }
    default:
        panic("non-exhaustive match")
    }
}

func classify(value int32) int32 {
    var t0 int32 = value % 3
    if t0 == 0 {
        if value >= 1 && value <= 9 {
            return 1
        }
        if value > 9 {
            if value >= 9 && value <= 20 {
                return 2
            } else {
                return 3
            }
        } else {
            return 3
        }
    } else {
        if value < 0 {
            return 4
        }
        if value >= 100 {
            return 5
        } else {
            return 6
        }
    }
}

func control(values *_goml_vec_Option__i32) int32 {
    var total int32 = 0
    var for_limit int = vec_len__Option__i32(values)
    var for_index int = 0
    Loop_loop0:
    for for_index < for_limit {
        var for_item _goml_Option__i32 = vec_get__Option__i32(values, for_index)
        for_index = for_index + 1
        if for_item != _goml_Option__i32(0) {
            var t3 int32 = int32(int64(uint64(for_item) - 1) - 2147483648)
            if t3 >= 100 {
                break Loop_loop0
            }
            if t3 < 0 {
                continue Loop_loop0
            }
            total = total + t3
            continue
        } else {
            return total * 1000
        }
    }
    return total
}

func closure(limit int32) func(_goml_Option__i32) int32 {
    var t0 closure_env_closure_0 = closure_env_closure_0{
        limit: limit,
    }
    return func(p0 _goml_Option__i32) int32 {
        return closure_closure_0_apply(t0, p0)
    }
}

func unit(value _goml_Option__i32) struct{} {
    if value != _goml_Option__i32(0) {
        var t0 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        if t0 == 5 {
            var value_2 string = "five"
            var t3 string = _goml_ToString_string_to_string(value_2)
            _goml_runtime_core_string_println(t3)
            return struct{}{}
        }
        var value_1 string = "some"
        var t1 string = _goml_ToString_string_to_string(value_1)
        _goml_runtime_core_string_println(t1)
        return struct{}{}
    } else {
        return struct{}{}
    }
}

func never(value _goml_Option__i32) int32 {
    var t0 int32
    if value == _goml_Option__i32(0) {
        return -1
    }
    var t2 int32 = int32(int64(uint64(value) - 1) - 2147483648)
    if t2 == 5 {
        return 55
    }
    t0 = t2
    return t0 + 1
}

func mutate(value _goml_Option__i32) int32 {
    var count *_goml_ref_int32 = ref__int32(0)
    var t0 closure_env_mutate_bump_0 = closure_env_mutate_bump_0{
        count: count,
    }
    var bump func(int32) _goml_Option__i32 = func(p0 int32) _goml_Option__i32 {
        return closure_mutate_bump_0_apply(t0, p0)
    }
    var t1 int32
    Shared_k0:
    for {
        if value == _goml_Option__i32(0) {
            t1 = 0
            break Shared_k0
        }
        var t5 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        var match_1 _goml_Option__i32 = bump(t5)
        if match_1 != _goml_Option__i32(0) {
            t1 = int32(int64(uint64(match_1) - 1) - 2147483648)
            break Shared_k0
        }
        var t6 int32 = t5 + 2
        var match _goml_Option__i32 = bump(t6)
        if match != _goml_Option__i32(0) {
            t1 = int32(int64(uint64(match) - 1) - 2147483648)
            break Shared_k0
        } else {
            t1 = 0
            break Shared_k0
        }
    }
    var t2 int32 = t1 * 10
    var t3 int32 = ref_get__int32(count)
    return t2 + t3
}

func eval(value _goml_Term__i32, other _goml_Term__bool) int32 {
    var t3 int32 = value._p0
    if other._p0 {
        return t3
    }
    var t0 int32 = value._p0
    if t0 > 5 {
        return -t0
    } else {
        return 0
    }
}

func main0() struct{} {
    var t0 [2]int32 = [2]int32{1, 2}
    var t1 *_goml_vec_int32 = vec_from_array__2_int32(t0)
    var t2 _goml_Option__i32 = _goml_Option__i32(uint64(int64(1) + 2147483648) + 1)
    var t3 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t4 int32 = order(t1, t2, t3)
    println__T_i32(t4)
    var t5 [2]int32 = [2]int32{1, 2}
    var t6 *_goml_vec_int32 = vec_from_array__2_int32(t5)
    var t7 _goml_Option__i32 = _goml_Option__i32(uint64(int64(3) + 2147483648) + 1)
    var t8 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t9 int32 = order(t6, t7, t8)
    println__T_i32(t9)
    var t10 [2]int32 = [2]int32{2, 1}
    var t11 *_goml_vec_int32 = vec_from_array__2_int32(t10)
    var t12 _goml_Option__i32 = _goml_Option__i32(uint64(int64(3) + 2147483648) + 1)
    var t13 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t14 int32 = order(t11, t12, t13)
    println__T_i32(t14)
    var t15 [1]int32 = [1]int32{2}
    var t16 *_goml_vec_int32 = func(values [1]int32) *_goml_vec_int32 {
        var storage struct {
            vector _goml_vec_int32
            values [1]int32
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t15)
    var t17 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t18 int32 = order(t16, _goml_Option__i32(0), t17)
    println__T_i32(t18)
    var t19 *_goml_vec_int32 = _goml_Vec_i32_new()
    var t20 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t21 int32 = order(t19, _goml_Option__i32(0), t20)
    println__T_i32(t21)
    var t22 *_goml_vec_int32 = _goml_Vec_i32_new()
    var t23 _goml_Option__i32 = _goml_Option__i32(uint64(int64(1) + 2147483648) + 1)
    var t24 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t25 int32 = order(t22, t23, t24)
    println__T_i32(t25)
    var t26 _goml_Tree = _goml_Tree{
        _p0: 1,
        _tag: 0,
    }
    var t27 *_goml_ref_Tree = _goml_Ref_Tree_new(t26)
    var t28 _goml_Tree = _goml_Tree{
        _p0: 2,
        _tag: 0,
    }
    var t29 *_goml_ref_Tree = _goml_Ref_Tree_new(t28)
    var t30 _goml_Tree = _goml_Tree{
        _p0: 3,
        _tag: 0,
    }
    var t31 *_goml_ref_Tree = _goml_Ref_Tree_new(t30)
    var t32 _goml_Tree = _goml_Tree{
        _p1: t29,
        _p2: t31,
        _tag: 1,
    }
    var t33 *_goml_ref_Tree = _goml_Ref_Tree_new(t32)
    var t34 _goml_Tree = _goml_Tree{
        _p1: t27,
        _p2: t33,
        _tag: 1,
    }
    var t35 int32 = sum(t34)
    println__T_i32(t35)
    var t36 _goml_Option__i32 = _goml_Option__i32(uint64(int64(1) + 2147483648) + 1)
    var for_source [2]_goml_Option__i32 = [2]_goml_Option__i32{_goml_Option__i32(0), t36}
    var for_limit int = 2
    var for_index int = 0
    for for_index < for_limit {
        var for_item_1 _goml_Option__i32 = for_source[for_index]
        for_index = for_index + 1
        var t141 _goml_Option__i32 = _goml_Option__i32(uint64(int64(1) + 2147483648) + 1)
        var t142 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
        var for_source_1 [3]_goml_Option__i32 = [3]_goml_Option__i32{_goml_Option__i32(0), t141, t142}
        var for_limit_2 int = 3
        var for_index_2 int = 0
        for for_index_2 < for_limit_2 {
            var for_item_2 _goml_Option__i32 = for_source_1[for_index_2]
            for_index_2 = for_index_2 + 1
            var t145 _goml_Option__i32 = _goml_Option__i32(uint64(int64(1) + 2147483648) + 1)
            var t146 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
            var for_source_2 [3]_goml_Option__i32 = [3]_goml_Option__i32{_goml_Option__i32(0), t145, t146}
            var for_limit_3 int = 3
            for for_index_3 := 0; for_index_3 < for_limit_3; for_index_3++ {
                var for_item_3 _goml_Option__i32 = for_source_2[for_index_3]
                var t149 string = shared(for_item_1, for_item_2, for_item_3)
                var t150 string = _goml_ToString_string_to_string(t149)
                _goml_runtime_core_string_println(t150)
            }
        }
    }
    var t37 _goml_Option__i32 = _goml_Option__i32(uint64(int64(4) + 2147483648) + 1)
    var t38 _goml_Option__Option__i32 = _goml_Option__Option__i32{
        _p0: t37,
        _tag: 1,
    }
    var t39 int32 = nested(t38)
    println__T_i32(t39)
    var t40 _goml_Option__i32 = _goml_Option__i32(uint64(int64(-4) + 2147483648) + 1)
    var t41 _goml_Option__Option__i32 = _goml_Option__Option__i32{
        _p0: t40,
        _tag: 1,
    }
    var t42 int32 = nested(t41)
    println__T_i32(t42)
    var t43 _goml_Option__Option__i32 = _goml_Option__Option__i32{
        _p0: _goml_Option__i32(0),
        _tag: 1,
    }
    var t44 int32 = nested(t43)
    println__T_i32(t44)
    var t45 int32 = nested(_goml_Option__Option__i32{
        _tag: 0,
    })
    println__T_i32(t45)
    var for_limit_1 int = 7
    for for_index_1 := 0; for_index_1 < for_limit_1; for_index_1++ {
        var for_item int32 = _goml_CLASSES[for_index_1]
        var t137 string = _goml_ToString_i32_to_string(for_item)
        _goml_runtime_core_string_println(t137)
    }
    var t46 int32 = classify(3)
    println__T_i32(t46)
    var t47 int32 = classify(12)
    println__T_i32(t47)
    var t48 int32 = classify(30)
    println__T_i32(t48)
    var t49 int32 = classify(-4)
    println__T_i32(t49)
    var t50 int32 = classify(100)
    println__T_i32(t50)
    var t51 int32 = classify(7)
    println__T_i32(t51)
    var t52 int32 = classify(0)
    println__T_i32(t52)
    var t53 _goml_Option__isize = _goml_Option__isize{
        _p0: 1,
        _tag: 1,
    }
    var t54 _goml_Option__isize = _goml_Option__isize{
        _p0: 2,
        _tag: 1,
    }
    var t55 string = generic__T_isize(t53, t54)
    println__T_string(t55)
    var t56 _goml_Option__string = _goml_Option__string{
        _p0: "a",
        _tag: 1,
    }
    var t57 string = generic__T_string(t56, _goml_Option__string{
        _tag: 0,
    })
    println__T_string(t57)
    var t58 _goml_Option__isize = _goml_Option__isize{
        _p0: 1,
        _tag: 1,
    }
    var t59 string = generic__T_isize(_goml_Option__isize{
        _tag: 0,
    }, t58)
    println__T_string(t59)
    var t60 _goml_Option__i32 = _goml_Option__i32(uint64(int64(1) + 2147483648) + 1)
    var t61 _goml_Option__i32 = _goml_Option__i32(uint64(int64(-5) + 2147483648) + 1)
    var t62 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t63 _goml_Option__i32 = _goml_Option__i32(uint64(int64(200) + 2147483648) + 1)
    var t64 _goml_Option__i32 = _goml_Option__i32(uint64(int64(7) + 2147483648) + 1)
    var t65 [5]_goml_Option__i32 = [5]_goml_Option__i32{t60, t61, t62, t63, t64}
    var t66 *_goml_vec_Option__i32 = func(values [5]_goml_Option__i32) *_goml_vec_Option__i32 {
        var storage struct {
            vector _goml_vec_Option__i32
            values [5]_goml_Option__i32
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t65)
    var t67 int32 = control(t66)
    println__T_i32(t67)
    var t68 _goml_Option__i32 = _goml_Option__i32(uint64(int64(1) + 2147483648) + 1)
    var t69 [2]_goml_Option__i32 = [2]_goml_Option__i32{t68, _goml_Option__i32(0)}
    var t70 *_goml_vec_Option__i32 = func(values [2]_goml_Option__i32) *_goml_vec_Option__i32 {
        var storage struct {
            vector _goml_vec_Option__i32
            values [2]_goml_Option__i32
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t69)
    var t71 int32 = control(t70)
    println__T_i32(t71)
    var f func(_goml_Option__i32) int32 = closure(5)
    var t72 _goml_Option__i32 = _goml_Option__i32(uint64(int64(3) + 2147483648) + 1)
    var t73 int32 = f(t72)
    println__T_i32(t73)
    var t74 _goml_Option__i32 = _goml_Option__i32(uint64(int64(7) + 2147483648) + 1)
    var t75 int32 = f(t74)
    println__T_i32(t75)
    var t76 int32 = f(_goml_Option__i32(0))
    println__T_i32(t76)
    var t77 _goml_Option__i32 = _goml_Option__i32(uint64(int64(5) + 2147483648) + 1)
    unit(t77)
    var t78 _goml_Option__i32 = _goml_Option__i32(uint64(int64(6) + 2147483648) + 1)
    unit(t78)
    unit(_goml_Option__i32(0))
    var t79 _goml_Option__i32 = _goml_Option__i32(uint64(int64(5) + 2147483648) + 1)
    var t80 int32 = never(t79)
    println__T_i32(t80)
    var t81 _goml_Option__i32 = _goml_Option__i32(uint64(int64(6) + 2147483648) + 1)
    var t82 int32 = never(t81)
    println__T_i32(t82)
    var t83 int32 = never(_goml_Option__i32(0))
    println__T_i32(t83)
    var t84 _goml_Option__i32 = _goml_Option__i32(uint64(int64(5) + 2147483648) + 1)
    var t85 int32 = mutate(t84)
    println__T_i32(t85)
    var t86 _goml_Option__i32 = _goml_Option__i32(uint64(int64(1) + 2147483648) + 1)
    var t87 int32 = mutate(t86)
    println__T_i32(t87)
    var t88 _goml_Option__i32 = _goml_Option__i32(uint64(int64(0) + 2147483648) + 1)
    var t89 int32 = mutate(t88)
    println__T_i32(t89)
    var t90 int32 = mutate(_goml_Option__i32(0))
    println__T_i32(t90)
    var t91 _goml_Term__i32 = _goml_Term__i32{
        _p0: 7,
        _tag: 0,
    }
    var t92 _goml_Term__bool = _goml_Term__bool{
        _p0: true,
        _tag: 0,
    }
    var t93 int32 = eval(t91, t92)
    println__T_i32(t93)
    var t94 _goml_Term__i32 = _goml_Term__i32{
        _p0: 7,
        _tag: 0,
    }
    var t95 _goml_Term__bool = _goml_Term__bool{
        _p0: false,
        _tag: 0,
    }
    var t96 int32 = eval(t94, t95)
    var t133 string = _goml_ToString_i32_to_string(t96)
    _goml_runtime_core_string_println(t133)
    var t97 int32
    var t131 int32 = 1
    var t132 bool = false
    Shared_inline_cont1:
    for {
        if t132 {
            t97 = t131
            break Shared_inline_cont1
        }
        var t128 int32 = 1
        if t128 > 5 {
            t97 = -t128
            break Shared_inline_cont1
        } else {
            t97 = 0
            break Shared_inline_cont1
        }
    }
    var t126 string = _goml_ToString_i32_to_string(t97)
    _goml_runtime_core_string_println(t126)
    var t98 _goml_Term__i32 = _goml_Term__i32{
        _p0: 1,
        _tag: 0,
    }
    var t99 *_goml_ref_Term__i32 = ref__Term__i32(t98)
    var t100 _goml_Term__i32 = _goml_Term__i32{
        _p0: 2,
        _tag: 0,
    }
    var t101 *_goml_ref_Term__i32 = ref__Term__i32(t100)
    var t102 _goml_Term__tuple_i32_and_i32 = _goml_Term__tuple_i32_and_i32{
        _p0: t99,
        _p1: t101,
        _tag: 0,
    }
    var t103 string = show_T_i32_i32(t102)
    var t122 string = _goml_ToString_string_to_string(t103)
    _goml_runtime_core_string_println(t122)
    var t104 _goml_Term__i32 = _goml_Term__i32{
        _p0: 1,
        _tag: 0,
    }
    var t105 *_goml_ref_Term__i32 = ref__Term__i32(t104)
    var t106 _goml_Term__bool = _goml_Term__bool{
        _p0: true,
        _tag: 0,
    }
    var t107 *_goml_ref_Term__bool = ref__Term__bool(t106)
    var t108 _goml_Term__tuple_i32_and_bool = _goml_Term__tuple_i32_and_bool{
        _p0: t105,
        _p1: t107,
        _tag: 0,
    }
    var t109 string = show_T_i32_bool(t108)
    var t118 string = _goml_ToString_string_to_string(t109)
    _goml_runtime_core_string_println(t118)
    var t110 _goml_Term__i32 = _goml_Term__i32{
        _p0: 3,
        _tag: 0,
    }
    var t111 string = show__T_i32(t110)
    var t116 string = _goml_ToString_string_to_string(t111)
    _goml_runtime_core_string_println(t116)
    var t112 _goml_Term__i32 = _goml_Term__i32{
        _p0: 4,
        _tag: 0,
    }
    var t113 string = show__T_i32(t112)
    var t114 string = _goml_ToString_string_to_string(t113)
    _goml_runtime_core_string_println(t114)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func println__T_i32(value int32) struct{} {
    var t0 string = __goml_builtin_int32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_i32_new() *_goml_vec_int32 {
    return vec_new__int32()
}

func _goml_Ref_Tree_new(value _goml_Tree) *_goml_ref_Tree {
    return ref__Tree(value)
}

func generic__T_isize(value _goml_Option__isize, other _goml_Option__isize) string {
    switch value._tag {
    case 0:
        return "-"
    case 1:
        var t0 int = value._p0
        if other._tag == 1 {
            var t4 int = other._p0
            var t5 string = __goml_builtin_int_to_string(t0)
            var t7 string = t5 + "/"
            var t8 string = __goml_builtin_int_to_string(t4)
            return t7 + t8
        }
        var t1 string = __goml_builtin_int_to_string(t0)
        return t1
    default:
        panic("non-exhaustive match")
    }
}

func generic__T_string(value _goml_Option__string, other _goml_Option__string) string {
    switch value._tag {
    case 0:
        return "-"
    case 1:
        var t0 string = value._p0
        if other._tag == 1 {
            var t3 string = other._p0
            var t4 string = t0
            var t6 string = t4 + "/"
            var t7 string = t3
            return t6 + t7
        }
        var t1 string = t0
        return t1
    default:
        panic("non-exhaustive match")
    }
}

func show_T_i32_i32(value _goml_Term__tuple_i32_and_i32) string {
    var t0 *_goml_ref_Term__i32 = value._p0
    var t1 *_goml_ref_Term__i32 = value._p1
    var t2 int32 = t0.value._p0
    var t3 int32 = t1.value._p0
    var t4 string = "nums "
    var t5 string = __goml_builtin_int32_to_string(t2)
    var t7 string = t4 + t5 + " "
    var t8 string = __goml_builtin_int32_to_string(t3)
    return t7 + t8
}

func show_T_i32_bool(value _goml_Term__tuple_i32_and_bool) string {
    var t16 *_goml_ref_Term__i32 = value._p0
    var t17 *_goml_ref_Term__bool = value._p1
    ref_get__Term__i32(t16)
    ref_get__Term__bool(t17)
    var t0 *_goml_ref_Term__i32 = value._p0
    var t1 *_goml_ref_Term__bool = value._p1
    var t2 string = "pair "
    var t3 _goml_Term__i32 = ref_get__Term__i32(t0)
    var t4 string = show__T_i32(t3)
    var t6 string = t2 + t4 + " "
    var t7 _goml_Term__bool = ref_get__Term__bool(t1)
    var t8 string
    var t10 bool = t7._p0
    var t11 string = "flag "
    var t12 string = _goml_ToString_bool_to_string(t10)
    t8 = t11 + t12
    return t6 + t8
}

func show__T_i32(value _goml_Term__i32) string {
    var t5 int32 = value._p0
    if t5 >= 1 && t5 <= 3 {
        return "small"
    }
    var t0 int32 = value._p0
    var t1 string = "num "
    var t2 string = __goml_builtin_int32_to_string(t0)
    return t1 + t2
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int32_to_string(value int32) string {
    var t0 int64 = int64(int32(value))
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

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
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

func closure_closure_f_0_apply(env closure_env_closure_f_0) int32 {
    var x int32 = env.x
    var limit int32 = env.limit
    return x + limit
}

func closure_closure_0_apply(env closure_env_closure_0, value _goml_Option__i32) int32 {
    var limit int32 = env.limit
    if value != _goml_Option__i32(0) {
        var t0 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        if t0 >= 0 && t0 <= 10 {
            if t0 < limit {
                return t0
            }
        }
        var t1 closure_env_closure_f_0 = closure_env_closure_f_0{
            x: t0,
            limit: limit,
        }
        var f func() int32 = func() int32 {
            return closure_closure_f_0_apply(t1)
        }
        return f()
    } else {
        return limit
    }
}

func closure_mutate_bump_0_apply(env closure_env_mutate_bump_0, x int32) _goml_Option__i32 {
    var count *_goml_ref_int32 = env.count
    var compound_old int32 = ref_get__int32(count)
    var compound_value int32 = 1
    var t0 int32 = compound_old + compound_value
    ref_set__int32(count, t0)
    if x > 2 {
        return _goml_Option__i32(uint64(int64(x) + 2147483648) + 1)
    } else {
        return _goml_Option__i32(0)
    }
}

func main() {
    main0()
}
