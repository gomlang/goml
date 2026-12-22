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

func array_get__3_int32(arr [3]int32, index int) int32 {
    return arr[index]
}

func array_get__2_Tuple2_int32_int32(arr [2]_goml_Tuple2_int32_int32, index int) _goml_Tuple2_int32_int32 {
    return arr[index]
}

func array_get__3_int(arr [3]int, index int) int {
    return arr[index]
}

func array_get__2_uint8(arr [2]uint8, index int) uint8 {
    return arr[index]
}

type _goml_vec_int struct {
    items []int
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_set__int(vec *_goml_vec_int, index int, value int) struct{} {
    vec.items[index] = value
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

type _goml_vec_Tuple3_string_int32_bool struct {
    items []_goml_Tuple3_string_int32_bool
}

func vec_get__Tuple3_string_int32_bool(vec *_goml_vec_Tuple3_string_int32_bool, index int) _goml_Tuple3_string_int32_bool {
    return vec.items[index]
}

func vec_len__Tuple3_string_int32_bool(vec *_goml_vec_Tuple3_string_int32_bool) int {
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

func ref_set__int(reference *_goml_ref_int, value int) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_entry_string_int32 struct {
    active bool
    key string
    value int32
}

type _goml_map_string_int32 struct {
    indices map[string]int
    entries []_goml_entry_string_int32
    membershipVersion uint64
    len int
}

func hashmap_new__string_int32() *_goml_map_string_int32 {
    return &_goml_map_string_int32{
        indices: make(map[string]int),
        entries: nil,
        len: 0,
    }
}

func hashmap_lookup__string_int32(m *_goml_map_string_int32, key string) (int32, bool, int, uint64) {
    if m == nil {
        var zero int32
        return zero, false, -1, 0
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if !found {
        var zero int32
        return zero, false, -1, 0
    }
    var entry _goml_entry_string_int32 = m.entries[index]
    if entry.active {
        return entry.value, true, index, 0
    }
    var zero int32
    return zero, false, index, 0
}

func hashmap_get__string_int32(m *_goml_map_string_int32, key string) _goml_Option__i32 {
    var value int32
    var ok bool
    value, ok, _, _ = hashmap_lookup__string_int32(m, key)
    if ok {
        return _goml_Option__i32(uint64(int64(value) + 2147483648) + 1)
    }
    return _goml_Option__i32(0)
}

func hashmap_set__string_int32(m *_goml_map_string_int32, key string, value int32) struct{} {
    if m == nil {
        return struct{}{}
    }
    var index int
    var found bool
    index, found = m.indices[key]
    if found {
        var entry _goml_entry_string_int32 = m.entries[index]
        if entry.active {
            m.entries[index].value = value
            return struct{}{}
        }
        m.entries[index] = _goml_entry_string_int32{
            active: true,
            key: key,
            value: value,
        }
        m.len = m.len + 1
        m.membershipVersion = m.membershipVersion + 1
        return struct{}{}
    }
    index = len(m.entries)
    m.indices[key] = index
    m.entries = append(m.entries, _goml_entry_string_int32{
        active: true,
        key: key,
        value: value,
    })
    m.len = m.len + 1
    m.membershipVersion = m.membershipVersion + 1
    return struct{}{}
}

type _goml_Tuple4_int32_int32_int32_int32 struct {
    _0 int32
    _1 int32
    _2 int32
    _3 int32
}

type _goml_Tuple2_int32_bool struct {
    _0 int32
    _1 bool
}

type _goml_Tuple2_Shape_int32 struct {
    _0 _goml_Shape
    _1 int32
}

type _goml_Tuple2_int32_int32 struct {
    _0 int32
    _1 int32
}

type _goml_Tuple2_int32_int struct {
    _0 int32
    _1 int
}

type _goml_Tuple4_16Tuple2_int32_int_int_int_int32 struct {
    _0 _goml_Tuple2_int32_int
    _1 int
    _2 int
    _3 int32
}

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
}

type _goml_Tuple3_string_int32_bool struct {
    _0 string
    _1 int32
    _2 bool
}

type _goml_Tuple3_int32_int32_int32 struct {
    _0 int32
    _1 int32
    _2 int32
}

type _goml_Tuple2_int32_string struct {
    _0 int32
    _1 string
}

type _goml_Tuple2_string_int32 struct {
    _0 string
    _1 int32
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

type _goml_Point struct {
    x int32
    y int32
}

type _goml_Counter struct {
    value int32
    pair _goml_Tuple2_int32_int32
    items [3]int32
}

type closure_env_main_0 struct {}

type closure_env_swap_0 struct {}

type closure_env_main_1 struct {}

type _goml_Ordering uint8

type _goml_Shape struct {
    _p0 int32
    _p1 int32
    _p2 int32
    _tag uint8
}

type _goml_Option__i32 uint64

type _goml_Option__tuple_i32_and_i32_and_i32 struct {
    _p0 _goml_Tuple3_int32_int32_int32
    _tag uint8
}

var _goml_ORIGIN _goml_Point = _goml_Point{
    x: 0,
    y: 0,
}

var _goml_PAIR _goml_Tuple2_int32_bool = _goml_Tuple2_int32_bool{
    _0: 7,
    _1: true,
}

var _goml_SOME_FIVE _goml_Option__i32 = _goml_Option__i32(uint64(int64(5) + 2147483648) + 1)

func vec_from_array__3_int(values [3]int) *_goml_vec_int {
    var storage struct {
        vector _goml_vec_int
        values [3]int
    }
    storage.values = values
    storage.vector.items = storage.values[0:len(storage.values)]
    return &storage.vector
}

func tuples(value _goml_Tuple4_int32_int32_int32_int32) int32 {
    var t0 int32 = value._0
    var t1 int32 = value._3
    switch t0 {
    case 1:
        return 1
    case 3:
        switch t1 {
        case 2:
            return 2
        case 4:
            return 3
        default:
            var t2 int32 = t0 * 100
            return t2 + t1
        }
    default:
        if t1 == 2 {
            return 2
        } else {
            var t4 int32 = t0 * 100
            return t4 + t1
        }
    }
}

func bytes(value []uint8) int32 {
    var length int = len(value)
    switch length {
    case 3:
        var t0 uint8 = value[0]
        switch t0 {
        case 71:
            var t1 uint8 = value[2]
            if t1 != 84 {
                return 5
            }
            var t2 uint8 = value[1]
            if t2 == 69 {
                return 1
            } else {
                return 5
            }
        case 80:
            return 4
        default:
            return 5
        }
    case 4:
        var t3 uint8 = value[0]
        if t3 != 80 {
            return 5
        }
        var t4 uint8 = value[3]
        if t4 != 84 {
            return 4
        }
        var t5 uint8 = value[2]
        if t5 != 83 {
            return 4
        }
        var t6 uint8 = value[1]
        if t6 == 79 {
            return 2
        } else {
            return 4
        }
    case 2:
        var t7 uint8 = value[0]
        switch t7 {
        case 92:
            var t8 uint8 = value[1]
            if t8 == 120 {
                return 3
            } else {
                return 5
            }
        case 80:
            return 4
        default:
            return 5
        }
    default:
        if length >= 1 {
            var t10 uint8 = value[0]
            if t10 == 80 {
                return 4
            } else {
                return 5
            }
        } else {
            return 5
        }
    }
}

func constants(value _goml_Point) string {
    var t0 int32 = value.x
    var t1 int32 = value.y
    if t0 != 0 {
        return "plane"
    }
    if t1 == 0 {
        return "origin"
    } else {
        return "axis"
    }
}

func more_constants(a _goml_Tuple2_int32_bool, b _goml_Option__i32) int32 {
    if b != _goml_Option__i32(0) {
        var t0 int32 = int32(int64(uint64(b) - 1) - 2147483648)
        if t0 == 5 {
            var t1 int32 = a._0
            var t2 bool = a._1
            if !t2 {
                return 3
            }
            if t1 == 7 {
                return 1
            } else {
                return 3
            }
        } else {
            var t3 int32 = a._0
            var t4 bool = a._1
            if !t4 {
                return 4
            }
            if t3 == 7 {
                return 2
            } else {
                return 4
            }
        }
    } else {
        var t5 int32 = a._0
        var t6 bool = a._1
        if !t6 {
            return 4
        }
        if t5 == 7 {
            return 2
        } else {
            return 4
        }
    }
}

func leading(value _goml_Shape) int32 {
    if value._tag == 0 || value._tag == 4 {
        return 1
    } else {
        return 2
    }
}

func nested_leading(value _goml_Tuple2_Shape_int32) int32 {
    var t0 _goml_Shape = value._0
    var t1 int32 = value._1
    switch t0._tag {
    case 0:
        if t1 == 1 || t1 == 2 {
            return 1
        } else {
            return 3
        }
    case 4:
        if t1 == 1 || t1 == 2 {
            return 1
        } else {
            return 2
        }
    default:
        return 3
    }
}

func params(_goml_m__d_param__0 _goml_Tuple2_int32_int32, _goml_m__d_param__1 _goml_Point, _goml_m__d_param__2 [3]int32, rest int32) int32 {
    var t0 int32 = _goml_m__d_param__0._0
    var t1 int32 = _goml_m__d_param__0._1
    var t2 int32 = _goml_m__d_param__1.x
    var t3 int32 = _goml_m__d_param__1.y
    var first int32 = array_get__3_int32(_goml_m__d_param__2, 0)
    var t4 int32 = t1 * 10
    var t5 int32 = t0 + t4
    var t6 int32 = t2 * 100
    var t7 int32 = t5 + t6
    var t8 int32 = t3 * 1000
    var t9 int32 = t7 + t8
    var t10 int32 = first * 10000
    var t11 int32 = t9 + t10
    var t12 int32 = rest * 100000
    return t11 + t12
}

func total(values [2]_goml_Tuple2_int32_int32, f func(_goml_Tuple2_int32_int32) int32) int32 {
    var t0 _goml_Tuple2_int32_int32 = array_get__2_Tuple2_int32_int32(values, 0)
    var t1 int32 = f(t0)
    var t2 _goml_Tuple2_int32_int32 = array_get__2_Tuple2_int32_int32(values, 1)
    var t3 int32 = f(t2)
    return t1 + t3
}

func assign() struct{} {
    var a int32 = 1
    var b int32 = 2
    var t0 _goml_Tuple2_int32_int32 = _goml_Tuple2_int32_int32{
        _0: b,
        _1: a,
    }
    var t1 int32 = t0._0
    var t2 int32 = t0._1
    a = t1
    b = t2
    var t3 string = __goml_builtin_int32_to_string(a)
    var t5 string = t3 + " "
    var t6 string = __goml_builtin_int32_to_string(b)
    var t7 string = t5 + t6
    var t67 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t67)
    var t8 [3]int = [3]int{1, 2, 3}
    var values *_goml_vec_int = vec_from_array__3_int(t8)
    var t9 [3]int = [3]int{30, 20, 10}
    var _goml_m__d_assign__1 int = array_get__3_int(t9, 2)
    var _goml_m__d_assign__0 int = array_get__3_int(t9, 0)
    var index int = 0
    vec_get__int(values, index)
    vec_set__int(values, index, _goml_m__d_assign__0)
    var index_1 int = 2
    vec_get__int(values, index_1)
    vec_set__int(values, index_1, _goml_m__d_assign__1)
    var t12 int = vec_get__int(values, 0)
    var t13 string = __goml_builtin_int_to_string(t12)
    var t15 string = t13 + " "
    var t16 int = vec_get__int(values, 1)
    var t17 string = __goml_builtin_int_to_string(t16)
    var t19 string = t15 + t17 + " "
    var t20 int = vec_get__int(values, 2)
    var t21 string = __goml_builtin_int_to_string(t20)
    var t22 string = t19 + t21
    var t62 string = _goml_ToString_string_to_string(t22)
    _goml_runtime_core_string_println(t62)
    var x int32
    var y int32
    var t23 int32 = 5
    var t24 int32 = 6
    x = t23
    y = t24
    var t25 string = __goml_builtin_int32_to_string(x)
    var t27 string = t25 + " "
    var t28 string = __goml_builtin_int32_to_string(y)
    var t29 string = t27 + t28
    var t58 string = _goml_ToString_string_to_string(t29)
    _goml_runtime_core_string_println(t58)
    var t30 int32 = 8
    var t31 int32 = 9
    a = t30
    b = t31
    var t32 _goml_Tuple2_int32_int = _goml_Tuple2_int32_int{
        _0: a,
        _1: 1,
    }
    var t33 _goml_Tuple4_16Tuple2_int32_int_int_int_int32 = _goml_Tuple4_16Tuple2_int32_int_int_int_int32{
        _0: t32,
        _1: 4,
        _2: 5,
        _3: b,
    }
    var t34 _goml_Tuple2_int32_int = t33._0
    var t35 int32 = t33._3
    x = t34._0
    y = t35
    var t37 string = __goml_builtin_int32_to_string(a)
    var t39 string = t37 + " "
    var t40 string = __goml_builtin_int32_to_string(b)
    var t42 string = t39 + t40 + " "
    var t43 string = __goml_builtin_int32_to_string(x)
    var t45 string = t42 + t43 + " "
    var t46 string = __goml_builtin_int32_to_string(y)
    var t47 string = t45 + t46
    var t52 string = _goml_ToString_string_to_string(t47)
    _goml_runtime_core_string_println(t52)
    var key int32 = 3
    if key > 0 {}
    return struct{}{}
}

func bytes_vec(value *_goml_vec_uint8) int32 {
    var length int = vec_len__uint8(value)
    switch length {
    case 0:
        return 0
    case 2:
        var t0 uint8 = vec_get__uint8(value, 0)
        if t0 == 97 {
            var t1 uint8 = vec_get__uint8(value, 1)
            if t1 == 98 {
                return 1
            } else {
                return 2
            }
        } else {
            if t0 >= 97 && t0 <= 122 {
                return 2
            } else {
                return 3
            }
        }
    default:
        var t5 uint8 = vec_get__uint8(value, 0)
        if t5 >= 97 && t5 <= 122 {
            return 2
        } else {
            return 3
        }
    }
}

func bytes_array(value [2]uint8) int32 {
    var t0 uint8 = array_get__2_uint8(value, 1)
    switch t0 {
    case 98:
        var t1 uint8 = array_get__2_uint8(value, 0)
        if t1 == 97 {
            return 1
        } else {
            return 3
        }
    case 100:
        var t2 uint8 = array_get__2_uint8(value, 0)
        if t2 == 99 {
            return 1
        } else {
            return 3
        }
    default:
        return 3
    }
}

func assignments() struct{} {
    var t0 _goml_Tuple2_int32_int32 = _goml_Tuple2_int32_int32{
        _0: 0,
        _1: 0,
    }
    var t1 [3]int32 = [3]int32{0, 0, 0}
    var counter _goml_Counter = _goml_Counter{
        value: 0,
        pair: t0,
        items: t1,
    }
    var t2 int32 = 1
    var t3 int32 = 2
    var t4 int32 = 3
    var place_parent _goml_Counter = counter
    var t5 _goml_Tuple2_int32_int32 = place_parent.pair
    var t6 *[3]int32 = &place_parent.items
    var t7 _goml_Counter = _goml_Counter{
        value: t2,
        pair: t5,
        items: *t6,
    }
    counter = t7
    var place_parent_1 _goml_Counter = counter
    var place_parent_2 _goml_Tuple2_int32_int32 = place_parent_1.pair
    var t9 int32 = place_parent_1.value
    var t10 int32 = place_parent_2._1
    var t11 _goml_Tuple2_int32_int32 = _goml_Tuple2_int32_int32{
        _0: t3,
        _1: t10,
    }
    var t12 *[3]int32 = &place_parent_1.items
    var t13 _goml_Counter = _goml_Counter{
        value: t9,
        pair: t11,
        items: *t12,
    }
    counter = t13
    var index int = 1
    _ = counter.items[index]
    var place_parent_3 _goml_Counter = counter
    var place_parent_4 *[3]int32 = &place_parent_3.items
    var t16 int32 = place_parent_3.value
    var t17 _goml_Tuple2_int32_int32 = place_parent_3.pair
    var t18 [3]int32 = *place_parent_4
    t18[index] = t4
    var t19 _goml_Counter = _goml_Counter{
        value: t16,
        pair: t17,
        items: t18,
    }
    counter = t19
    var t21 int32 = counter.value
    var t22 string = __goml_builtin_int32_to_string(t21)
    var t24 string = t22 + " "
    var t26 int32 = counter.pair._0
    var t27 string = __goml_builtin_int32_to_string(t26)
    var t29 string = t24 + t27 + " "
    var t30 [3]int32 = counter.items
    var t31 int32 = array_get__3_int32(t30, 1)
    var t32 string = __goml_builtin_int32_to_string(t31)
    var t33 string = t29 + t32
    var t84 string = _goml_ToString_string_to_string(t33)
    _goml_runtime_core_string_println(t84)
    var map_ *_goml_map_string_int32 = hashmap_new__string_int32()
    var t34 int32 = 1
    var t35 int32 = 2
    var index_1 string = "a"
    hashmap_get__string_int32(map_, index_1)
    hashmap_set__string_int32(map_, index_1, t34)
    var index_2 string = "b"
    hashmap_get__string_int32(map_, index_2)
    hashmap_set__string_int32(map_, index_2, t35)
    var t38 _goml_Option__i32 = hashmap_get__string_int32(map_, "a")
    var t39 int32
    var fallback_1 int32 = 0
    if t38 != _goml_Option__i32(0) {
        t39 = int32(int64(uint64(t38) - 1) - 2147483648)
    } else {
        t39 = fallback_1
    }
    var t40 _goml_Option__i32 = hashmap_get__string_int32(map_, "b")
    var t41 int32
    var fallback int32 = 0
    if t40 != _goml_Option__i32(0) {
        t41 = int32(int64(uint64(t40) - 1) - 2147483648)
    } else {
        t41 = fallback
    }
    var t42 int32 = t39 + t41
    var t79 string = _goml_ToString_i32_to_string(t42)
    _goml_runtime_core_string_println(t79)
    var cell *_goml_ref_int
    var value_1 int = 3
    cell = ref__int(value_1)
    var t43 [3]int = [3]int{10, 20, 30}
    var values *_goml_vec_int = vec_from_array__3_int(t43)
    var i int
    var t44 int = 2
    var t45 int = 99
    i = t44
    var index_3 int = i
    vec_get__int(values, index_3)
    vec_set__int(values, index_3, t45)
    var t47 string = __goml_builtin_int_to_string(i)
    var t49 string = t47 + " "
    var t50 int = vec_get__int(values, 0)
    var t51 string = __goml_builtin_int_to_string(t50)
    var t53 string = t49 + t51 + " "
    var t54 int = vec_get__int(values, 2)
    var t55 string = __goml_builtin_int_to_string(t54)
    var t56 string = t53 + t55
    var t73 string = _goml_ToString_string_to_string(t56)
    _goml_runtime_core_string_println(t73)
    var a int = 1
    var b int = 1
    var for_index int = 0
    var for_limit int = 5
    for for_index < for_limit {
        for_index = for_index + 1
        var t69 int = a + b
        var t70 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
            _0: b,
            _1: t69,
        }
        var t71 int = t70._0
        var t72 int = t70._1
        a = t71
        b = t72
    }
    var t57 string = __goml_builtin_int_to_string(a)
    var t59 string = t57 + " "
    var t60 string = __goml_builtin_int_to_string(b)
    var t61 string = t59 + t60
    var t63 string = _goml_ToString_string_to_string(t61)
    _goml_runtime_core_string_println(t63)
    var value int = 4
    ref_set__int(cell, value)
    return struct{}{}
}

func iterate(values *_goml_vec_Tuple3_string_int32_bool) int32 {
    var total_1 int32 = 0
    var for_limit int = vec_len__Tuple3_string_int32_bool(values)
    for for_index := 0; for_index < for_limit; for_index++ {
        var for_item_1 _goml_Tuple3_string_int32_bool = vec_get__Tuple3_string_int32_bool(values, for_index)
        var t9 int32 = for_item_1._1
        total_1 = total_1 + t9
    }
    var for_limit_1 int = vec_len__Tuple3_string_int32_bool(values)
    for for_index_1 := 0; for_index_1 < for_limit_1; for_index_1++ {
        var for_item _goml_Tuple3_string_int32_bool = vec_get__Tuple3_string_int32_bool(values, for_index_1)
        var t2 string = for_item._0
        var compound_old int32 = total_1
        var t3 int = _goml_runtime_core_string_len(t2)
        var compound_value int32 = int32(int(t3))
        total_1 = compound_old + compound_value
    }
    return total_1
}

func letelse(value _goml_Option__tuple_i32_and_i32_and_i32) int32 {
    if value._tag != 1 {
        return -1
    }
    var t0 _goml_Tuple3_int32_int32_int32 = value._p0
    var t1 int32 = t0._0
    var t2 int32 = t0._2
    if t2 >= 1 {
        return t1
    } else {
        return -1
    }
}

func cond(value int32) bool {
    if value <= 5 {
        return true
    } else {
        return false
    }
}

func main0() struct{} {
    var for_source [8]int32 = [8]int32{-4, 0, 1, 9, 10, 20, 21, 1000}
    var for_limit int = 8
    var for_index int = 0
    for for_index < for_limit {
        var for_item_2 int32 = for_source[for_index]
        for_index = for_index + 1
        var t103 string
        if for_item_2 < 0 {
            t103 = "negative"
        } else {
            if for_item_2 == 0 {
                t103 = "zero"
            } else {
                if for_item_2 < 10 {
                    t103 = "small"
                } else {
                    if for_item_2 <= 20 {
                        t103 = "middle"
                    } else {
                        t103 = "large"
                    }
                }
            }
        }
        var t104 string = _goml_ToString_string_to_string(t103)
        _goml_runtime_core_string_println(t104)
    }
    var for_source_1 [4]rune = [4]rune{33, 53, 66, 122}
    var for_limit_1 int = 4
    var for_index_1 int = 0
    for for_index_1 < for_limit_1 {
        var for_item_1 rune = for_source_1[for_index_1]
        for_index_1 = for_index_1 + 1
        var t95 int32
        if for_item_1 <= 47 {
            t95 = 0
        } else {
            if for_item_1 <= 57 {
                t95 = 1
            } else {
                if for_item_1 >= 97 {
                    t95 = 2
                } else {
                    t95 = 3
                }
            }
        }
        var t96 string = _goml_ToString_i32_to_string(t95)
        _goml_runtime_core_string_println(t96)
    }
    var t0 _goml_Tuple4_int32_int32_int32_int32 = _goml_Tuple4_int32_int32_int32_int32{
        _0: 1,
        _1: 0,
        _2: 0,
        _3: 0,
    }
    var t1 int32 = tuples(t0)
    println__T_i32(t1)
    var t2 _goml_Tuple4_int32_int32_int32_int32 = _goml_Tuple4_int32_int32_int32_int32{
        _0: 0,
        _1: 0,
        _2: 0,
        _3: 2,
    }
    var t3 int32 = tuples(t2)
    println__T_i32(t3)
    var t4 _goml_Tuple4_int32_int32_int32_int32 = _goml_Tuple4_int32_int32_int32_int32{
        _0: 3,
        _1: 0,
        _2: 0,
        _3: 4,
    }
    var t5 int32 = tuples(t4)
    println__T_i32(t5)
    var t6 _goml_Tuple4_int32_int32_int32_int32 = _goml_Tuple4_int32_int32_int32_int32{
        _0: 5,
        _1: 0,
        _2: 0,
        _3: 6,
    }
    var t7 int32 = tuples(t6)
    println__T_i32(t7)
    var for_source_2 [2]*_goml_vec_uint8 = [2]*_goml_vec_uint8{&_goml_vec_uint8{
        items: []uint8{71, 69, 84},
    }, &_goml_vec_uint8{
        items: []uint8{80, 85, 84},
    }}
    var for_limit_2 int = 2
    for for_index_2 := 0; for_index_2 < for_limit_2; for_index_2++ {
        var for_item *_goml_vec_uint8 = for_source_2[for_index_2]
        var t87 []uint8
        var t91 int = _goml_Vec_u8_len(for_item)
        t87 = func(p0 *_goml_vec_uint8, p1 int, p2 int) []uint8 {
            var view []uint8 = p0.items[p1:p2]
            if p2 > len(p0.items) {
                panic("slice bounds out of range")
            }
            return view
        }(for_item, 0, t91)
        var t88 int32 = bytes(t87)
        var t89 string = _goml_ToString_i32_to_string(t88)
        _goml_runtime_core_string_println(t89)
    }
    var t8 []uint8 = _goml_Vec_u8_as_slice(&_goml_vec_uint8{
        items: []uint8{80, 79, 83, 84},
    })
    var t9 int32 = bytes(t8)
    println__T_i32(t9)
    var t10 []uint8 = _goml_Vec_u8_as_slice(&_goml_vec_uint8{
        items: []uint8{92, 120},
    })
    var t11 int32 = bytes(t10)
    println__T_i32(t11)
    var t12 []uint8 = _goml_Vec_u8_as_slice(&_goml_vec_uint8{
        items: []uint8{},
    })
    var t13 int32 = bytes(t12)
    println__T_i32(t13)
    var t14 string = constants(_goml_ORIGIN)
    println__T_string(t14)
    var t15 _goml_Point = _goml_Point{
        x: 0,
        y: 1,
    }
    var t16 string = constants(t15)
    println__T_string(t16)
    var t17 _goml_Point = _goml_Point{
        x: 1,
        y: 1,
    }
    var t18 string = constants(t17)
    println__T_string(t18)
    var t19 int32 = more_constants(_goml_PAIR, _goml_SOME_FIVE)
    println__T_i32(t19)
    var t20 int32 = more_constants(_goml_PAIR, _goml_Option__i32(0))
    println__T_i32(t20)
    var t21 _goml_Tuple2_int32_bool = _goml_Tuple2_int32_bool{
        _0: 7,
        _1: false,
    }
    var t22 _goml_Option__i32 = _goml_Option__i32(uint64(int64(5) + 2147483648) + 1)
    var t23 int32 = more_constants(t21, t22)
    println__T_i32(t23)
    var t24 _goml_Tuple2_int32_bool = _goml_Tuple2_int32_bool{
        _0: 0,
        _1: true,
    }
    var t25 _goml_Option__i32 = _goml_Option__i32(uint64(int64(4) + 2147483648) + 1)
    var t26 int32 = more_constants(t24, t25)
    println__T_i32(t26)
    var t27 int32 = leading(_goml_Shape{
        _tag: 4,
    })
    println__T_i32(t27)
    var t28 _goml_Shape = _goml_Shape{
        _p0: 1,
        _p1: 1,
        _tag: 1,
    }
    var t29 int32 = leading(t28)
    println__T_i32(t29)
    var t30 _goml_Shape = _goml_Shape{
        _p0: 5,
        _tag: 0,
    }
    var t31 _goml_Tuple2_Shape_int32 = _goml_Tuple2_Shape_int32{
        _0: t30,
        _1: 2,
    }
    var t32 int32 = nested_leading(t31)
    println__T_i32(t32)
    var t33 _goml_Tuple2_Shape_int32 = _goml_Tuple2_Shape_int32{
        _0: _goml_Shape{
            _tag: 4,
        },
        _1: 3,
    }
    var t34 int32 = nested_leading(t33)
    println__T_i32(t34)
    var t35 _goml_Shape = _goml_Shape{
        _p0: 5,
        _tag: 0,
    }
    var t36 _goml_Tuple2_Shape_int32 = _goml_Tuple2_Shape_int32{
        _0: t35,
        _1: 3,
    }
    var t37 int32 = nested_leading(t36)
    println__T_i32(t37)
    var t38 _goml_Tuple2_int32_int32 = _goml_Tuple2_int32_int32{
        _0: 1,
        _1: 2,
    }
    var t39 _goml_Point = _goml_Point{
        x: 3,
        y: 4,
    }
    var t40 [3]int32 = [3]int32{5, 0, 0}
    var t41 int32 = params(t38, t39, t40, 6)
    println__T_i32(t41)
    var t42 _goml_Tuple2_int32_int32 = _goml_Tuple2_int32_int32{
        _0: 1,
        _1: 2,
    }
    var t43 _goml_Tuple2_int32_int32 = _goml_Tuple2_int32_int32{
        _0: 3,
        _1: 4,
    }
    var pairs [2]_goml_Tuple2_int32_int32 = [2]_goml_Tuple2_int32_int32{t42, t43}
    var t44 closure_env_main_0 = closure_env_main_0{}
    var t45 func(_goml_Tuple2_int32_int32) int32 = func(p0 _goml_Tuple2_int32_int32) int32 {
        return closure_main_0_apply(t44, p0)
    }
    var t46 int32 = total(pairs, t45)
    println__T_i32(t46)
    var t47 closure_env_swap_0 = closure_env_swap_0{}
    var swap func(_goml_Tuple2_int32_string, _goml_Point) _goml_Tuple2_string_int32 = func(p0 _goml_Tuple2_int32_string, p1 _goml_Point) _goml_Tuple2_string_int32 {
        return closure_swap_0_apply(t47, p0, p1)
    }
    var t48 _goml_Tuple2_int32_string = _goml_Tuple2_int32_string{
        _0: 1,
        _1: "one",
    }
    var t49 _goml_Point = _goml_Point{
        x: 2,
        y: 0,
    }
    var t50 _goml_Tuple2_string_int32 = swap(t48, t49)
    var t51 int32 = t50._1
    println__T_i32(t51)
    assign()
    var t52 int32 = bytes_vec(&_goml_vec_uint8{
        items: []uint8{97, 98},
    })
    println__T_i32(t52)
    var t53 int32 = bytes_vec(&_goml_vec_uint8{
        items: []uint8{},
    })
    println__T_i32(t53)
    var t54 int32 = bytes_vec(&_goml_vec_uint8{
        items: []uint8{122, 122},
    })
    println__T_i32(t54)
    var t55 int32 = bytes_vec(&_goml_vec_uint8{
        items: []uint8{48},
    })
    println__T_i32(t55)
    var t56 [2]uint8 = [2]uint8{99, 100}
    var t57 int32 = bytes_array(t56)
    println__T_i32(t57)
    var t58 [2]uint8 = [2]uint8{99, 101}
    var t59 int32 = bytes_array(t58)
    println__T_i32(t59)
    assignments()
    var t60 _goml_Tuple3_string_int32_bool = _goml_Tuple3_string_int32_bool{
        _0: "ab",
        _1: 10,
        _2: true,
    }
    var t61 _goml_Tuple3_string_int32_bool = _goml_Tuple3_string_int32_bool{
        _0: "c",
        _1: 20,
        _2: false,
    }
    var t62 [2]_goml_Tuple3_string_int32_bool = [2]_goml_Tuple3_string_int32_bool{t60, t61}
    var t63 *_goml_vec_Tuple3_string_int32_bool = func(values [2]_goml_Tuple3_string_int32_bool) *_goml_vec_Tuple3_string_int32_bool {
        var storage struct {
            vector _goml_vec_Tuple3_string_int32_bool
            values [2]_goml_Tuple3_string_int32_bool
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t62)
    var t64 int32 = iterate(t63)
    println__T_i32(t64)
    var t65 _goml_Tuple3_int32_int32_int32 = _goml_Tuple3_int32_int32_int32{
        _0: 5,
        _1: 6,
        _2: 7,
    }
    var t66 _goml_Option__tuple_i32_and_i32_and_i32 = _goml_Option__tuple_i32_and_i32_and_i32{
        _p0: t65,
        _tag: 1,
    }
    var t67 int32 = letelse(t66)
    println__T_i32(t67)
    var t68 _goml_Tuple3_int32_int32_int32 = _goml_Tuple3_int32_int32_int32{
        _0: 5,
        _1: 6,
        _2: 0,
    }
    var t69 _goml_Option__tuple_i32_and_i32_and_i32 = _goml_Option__tuple_i32_and_i32_and_i32{
        _p0: t68,
        _tag: 1,
    }
    var t70 int32 = letelse(t69)
    println__T_i32(t70)
    var t71 int32 = letelse(_goml_Option__tuple_i32_and_i32_and_i32{
        _tag: 0,
    })
    println__T_i32(t71)
    var t72 bool = cond(5)
    var t83 string = _goml_ToString_bool_to_string(t72)
    _goml_runtime_core_string_println(t83)
    var t73 bool = cond(6)
    var t81 string = _goml_ToString_bool_to_string(t73)
    _goml_runtime_core_string_println(t81)
    var t74 closure_env_main_1 = closure_env_main_1{}
    var t75 func(int32, _goml_Tuple2_int32_int32) int32 = func(p0 int32, p1 _goml_Tuple2_int32_int32) int32 {
        return closure_main_1_apply(t74, p0, p1)
    }
    var t76 int32
    var t79 _goml_Tuple2_int32_int32 = _goml_Tuple2_int32_int32{
        _0: 2,
        _1: 3,
    }
    t76 = t75(1, t79)
    var t77 string = _goml_ToString_i32_to_string(t76)
    _goml_runtime_core_string_println(t77)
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

func _goml_Vec_u8_as_slice(self *_goml_vec_uint8) []uint8 {
    var t0 int = vec_len__uint8(self)
    return func(p0 *_goml_vec_uint8, p1 int, p2 int) []uint8 {
        var view []uint8 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(self, 0, t0)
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

func _goml_Vec_u8_len(self *_goml_vec_uint8) int {
    return vec_len__uint8(self)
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
    var bytes_1 *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int = vec_len__uint8(reversed)
        if offset < t4 {
            var t6 int = vec_len__uint8(reversed)
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes_1, t9)
            var compound_old int = offset
            var compound_value int = 1
            offset = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes_1)
    return t2._1
}

func closure_main_0_apply(env closure_env_main_0, _goml_m__d_param__0 _goml_Tuple2_int32_int32) int32 {
    var t0 int32 = _goml_m__d_param__0._0
    var t1 int32 = _goml_m__d_param__0._1
    return t0 * t1
}

func closure_swap_0_apply(env closure_env_swap_0, _goml_m__d_param__0 _goml_Tuple2_int32_string, _goml_m__d_param__1 _goml_Point) _goml_Tuple2_string_int32 {
    var t0 int32 = _goml_m__d_param__0._0
    var t1 string = _goml_m__d_param__0._1
    var t2 int32 = _goml_m__d_param__1.x
    var t3 int32 = t0 + t2
    return _goml_Tuple2_string_int32{
        _0: t1,
        _1: t3,
    }
}

func closure_main_1_apply(env closure_env_main_1, a int32, _goml_m__d_param__0 _goml_Tuple2_int32_int32) int32 {
    var t0 int32 = _goml_m__d_param__0._0
    var t1 int32 = _goml_m__d_param__0._1
    var t2 int32 = a * 100
    var t3 int32 = t0 * 10
    var t4 int32 = t2 + t3
    return t4 + t1
}

func main() {
    main0()
}
