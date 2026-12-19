package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_get(s string, i int) rune {
    return rune(s[i])
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_char_to_string(x rune) string {
    return string(x)
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_EnvEntry struct {
    items []_goml_EnvEntry
}

func vec_new__EnvEntry() *_goml_vec_EnvEntry {
    return &_goml_vec_EnvEntry{
        items: nil,
    }
}

func vec_with_capacity__EnvEntry(capacity int) *_goml_vec_EnvEntry {
    return &_goml_vec_EnvEntry{
        items: make([]_goml_EnvEntry, 0, capacity),
    }
}

func vec_push__EnvEntry(vec *_goml_vec_EnvEntry, elem _goml_EnvEntry) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__EnvEntry(vec *_goml_vec_EnvEntry, index int) _goml_EnvEntry {
    return vec.items[index]
}

func vec_len__EnvEntry(vec *_goml_vec_EnvEntry) int {
    return int(len(vec.items))
}

type _goml_vec_SubstEntry struct {
    items []_goml_SubstEntry
}

func vec_new__SubstEntry() *_goml_vec_SubstEntry {
    return &_goml_vec_SubstEntry{
        items: nil,
    }
}

func vec_with_capacity__SubstEntry(capacity int) *_goml_vec_SubstEntry {
    return &_goml_vec_SubstEntry{
        items: make([]_goml_SubstEntry, 0, capacity),
    }
}

func vec_push__SubstEntry(vec *_goml_vec_SubstEntry, elem _goml_SubstEntry) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__SubstEntry(vec *_goml_vec_SubstEntry, index int) _goml_SubstEntry {
    return vec.items[index]
}

func vec_len__SubstEntry(vec *_goml_vec_SubstEntry) int {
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

type _goml_ref_Tv struct {
    value _goml_Tv
}

func ref__Tv(value _goml_Tv) *_goml_ref_Tv {
    return &_goml_ref_Tv{
        value: value,
    }
}

func ref_get__Tv(reference *_goml_ref_Tv) _goml_Tv {
    return reference.value
}

func ref_set__Tv(reference *_goml_ref_Tv, value _goml_Tv) struct{} {
    reference.value = value
    return struct{}{}
}

func ptr_eq__Tv(a *_goml_ref_Tv, b *_goml_ref_Tv) bool {
    return a == b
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

type _goml_ref_Option__Typ struct {
    value _goml_Option__Typ
}

func ref__Option__Typ(value _goml_Option__Typ) *_goml_ref_Option__Typ {
    return &_goml_ref_Option__Typ{
        value: value,
    }
}

func ref_get__Option__Typ(reference *_goml_ref_Option__Typ) _goml_Option__Typ {
    return reference.value
}

func ref_set__Option__Typ(reference *_goml_ref_Option__Typ, value _goml_Option__Typ) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_bool struct {
    value bool
}

func ref__bool(value bool) *_goml_ref_bool {
    return &_goml_ref_bool{
        value: value,
    }
}

func ref_get__bool(reference *_goml_ref_bool) bool {
    return reference.value
}

func ref_set__bool(reference *_goml_ref_bool, value bool) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_Tuple2_Typ_Vec_SubstEntry struct {
    _0 _goml_Typ
    _1 *_goml_vec_SubstEntry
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

type _goml_CheckerState struct {
    gensym_counter *_goml_ref_int32
    current_level *_goml_ref_int32
}

type _goml_EnvEntry struct {
    name string
    ty _goml_Typ
}

type _goml_SubstEntry struct {
    name string
    ty _goml_Typ
}

type _goml_Ordering uint8

type _goml_Exp struct {
    _node *_goml_Exp_node
}

type _goml_Exp_node struct {
    _p0 string
    _p1 _goml_Exp
    _p2 _goml_Exp
    _tag uint8
}

func _goml_enum_tag_Exp(value _goml_Exp) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

type _goml_Typ struct {
    _node *_goml_Typ_node
}

type _goml_Typ_node struct {
    _p1 string
    _p0 *_goml_ref_Tv
    _p2 _goml_Typ
    _p3 _goml_Typ
    _tag uint8
}

func _goml_enum_tag_Typ(value _goml_Typ) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

type _goml_Tv interface {
    isTv()
}

type _goml_Unbound struct {
    _0 string
    _1 int32
}

func (_ _goml_Unbound) isTv() {}

type _goml_Link struct {
    _0 _goml_Typ
}

func (_ _goml_Link) isTv() {}

type _goml_Option__Typ struct {
    _p0 _goml_Typ
    _tag uint8
}

type _goml_Result__unit__string struct {
    _p0 string
    _tag uint8
}

type _goml_Result__Typ__string struct {
    _p1 string
    _p0 _goml_Typ
    _tag uint8
}

func state_new() _goml_CheckerState {
    var t0 *_goml_ref_int32
    var value_1 int32 = 0
    var t4 *_goml_ref_int32 = ref__int32(value_1)
    t0 = t4
    var t1 *_goml_ref_int32
    var value int32 = 1
    var t3 *_goml_ref_int32 = ref__int32(value)
    t1 = t3
    var t2 _goml_CheckerState = _goml_CheckerState{
        gensym_counter: t0,
        current_level: t1,
    }
    return t2
}

func reset_type_variables(st _goml_CheckerState) struct{} {
    var t2 *_goml_ref_int32 = st.gensym_counter
    _goml_Ref_i32_set(t2, 0)
    var t0 *_goml_ref_int32 = st.current_level
    _goml_Ref_i32_set(t0, 1)
    return struct{}{}
}

func nth_letter(n int32) rune {
    switch n {
    case 0:
        return 97
    case 1:
        return 98
    case 2:
        return 99
    case 3:
        return 100
    case 4:
        return 101
    case 5:
        return 102
    case 6:
        return 103
    case 7:
        return 104
    case 8:
        return 105
    case 9:
        return 106
    case 10:
        return 107
    case 11:
        return 108
    case 12:
        return 109
    case 13:
        return 110
    case 14:
        return 111
    case 15:
        return 112
    case 16:
        return 113
    case 17:
        return 114
    case 18:
        return 115
    case 19:
        return 116
    case 20:
        return 117
    case 21:
        return 118
    case 22:
        return 119
    case 23:
        return 120
    case 24:
        return 121
    case 25:
        return 122
    default:
        return 97
    }
}

func gensym(st _goml_CheckerState) string {
    var t0 *_goml_ref_int32 = st.gensym_counter
    var n int32
    var t11 int32 = ref_get__int32(t0)
    n = t11
    var t1 *_goml_ref_int32 = st.gensym_counter
    var t2 int32 = n + 1
    ref_set__int32(t1, t2)
    var t4 bool = n < 26
    if t4 {
        var t5 rune = nth_letter(n)
        var t6 string = char_to_string_1(t5)
        return t6
    } else {
        var t7 string
        var t9 string = __goml_builtin_int32_to_string(n)
        t7 = t9
        var t8 string = "t" + t7
        return t8
    }
}

func typ_is_arrow(ty _goml_Typ) bool {
    switch _goml_enum_tag_Typ(ty) {
    case 0:
        var t0 *_goml_ref_Tv = ty._node._p0
        var t1 _goml_Tv
        var t4 _goml_Tv = ref_get__Tv(t0)
        t1 = t4
        switch t1.(type) {
        case _goml_Link:
            var t2 _goml_Typ = t1.(_goml_Link)._0
            var t3 bool = typ_is_arrow(t2)
            return t3
        default:
            return false
        }
    case 2:
        return true
    default:
        return false
    }
}

func typ_to_string(ty _goml_Typ) string {
    switch _goml_enum_tag_Typ(ty) {
    case 0:
        var t0 *_goml_ref_Tv = ty._node._p0
        var t1 _goml_Tv
        var t6 _goml_Tv = ref_get__Tv(t0)
        t1 = t6
        switch t1.(type) {
        case _goml_Unbound:
            var t2 string = t1.(_goml_Unbound)._0
            var t3 string = "'" + t2
            return t3
        case _goml_Link:
            var t4 _goml_Typ = t1.(_goml_Link)._0
            var t5 string = typ_to_string(t4)
            return t5
        default:
            panic("non-exhaustive match")
        }
    case 1:
        var t7 string = ty._node._p1
        var t8 string = "'" + t7
        return t8
    case 2:
        var t9 _goml_Typ = ty._node._p2
        var t10 _goml_Typ = ty._node._p3
        var t11 bool = typ_is_arrow(t9)
        var t12 string
        if t11 {
            var t15 string = typ_to_string(t9)
            var t16 string = "(" + t15
            var t17 string = t16 + ")"
            t12 = t17
        } else {
            var t18 string = typ_to_string(t9)
            t12 = t18
        }
        var s2 string = typ_to_string(t10)
        var t13 string = t12 + " -> "
        var t14 string = t13 + s2
        return t14
    default:
        panic("non-exhaustive match")
    }
}

func env_empty() *_goml_vec_EnvEntry {
    var t0 *_goml_vec_EnvEntry = vec_new__EnvEntry()
    return t0
}

func env_lookup(env *_goml_vec_EnvEntry, name string) _goml_Option__Typ {
    var t0 int
    var t26 int = vec_len__EnvEntry(env)
    t0 = t26
    var t1 int = t0 - 1
    var i *_goml_ref_int
    var t25 *_goml_ref_int = ref__int(t1)
    i = t25
    var found *_goml_ref_Option__Typ
    var t24 *_goml_ref_Option__Typ = ref__Option__Typ(_goml_Option__Typ{
        _tag: 0,
    })
    found = t24
    var done *_goml_ref_bool
    var value_1 bool = false
    var t23 *_goml_ref_bool = ref__bool(value_1)
    done = t23
    Loop_loop0:
    for {
        var t3 bool
        var t22 bool = ref_get__bool(done)
        t3 = t22
        var t4 bool = !t3
        var t5 bool
        if t4 {
            var t19 int
            var t21 int = ref_get__int(i)
            t19 = t21
            var t20 bool = t19 >= 0
            t5 = t20
        } else {
            t5 = false
        }
        if t5 {
            var t6 int
            var t18 int = ref_get__int(i)
            t6 = t18
            var entry _goml_EnvEntry = vec_get__EnvEntry(env, t6)
            var t7 string = entry.name
            var t8 bool = t7 == name
            if t8 {
                var t9 _goml_Typ = entry.ty
                var t10 _goml_Option__Typ = _goml_Option__Typ{
                    _p0: t9,
                    _tag: 1,
                }
                ref_set__Option__Typ(found, t10)
                var value bool = true
                ref_set__bool(done, value)
                continue
            } else {
                var t14 int
                var t17 int = ref_get__int(i)
                t14 = t17
                var t15 int = t14 - 1
                ref_set__int(i, t15)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    var t2 _goml_Option__Typ = ref_get__Option__Typ(found)
    return t2
}

func subst_lookup(subst *_goml_vec_SubstEntry, name string) _goml_Option__Typ {
    var t0 int
    var t26 int = vec_len__SubstEntry(subst)
    t0 = t26
    var t1 int = t0 - 1
    var i *_goml_ref_int
    var t25 *_goml_ref_int = ref__int(t1)
    i = t25
    var found *_goml_ref_Option__Typ
    var t24 *_goml_ref_Option__Typ = ref__Option__Typ(_goml_Option__Typ{
        _tag: 0,
    })
    found = t24
    var done *_goml_ref_bool
    var value_1 bool = false
    var t23 *_goml_ref_bool = ref__bool(value_1)
    done = t23
    Loop_loop0:
    for {
        var t3 bool
        var t22 bool = ref_get__bool(done)
        t3 = t22
        var t4 bool = !t3
        var t5 bool
        if t4 {
            var t19 int
            var t21 int = ref_get__int(i)
            t19 = t21
            var t20 bool = t19 >= 0
            t5 = t20
        } else {
            t5 = false
        }
        if t5 {
            var t6 int
            var t18 int = ref_get__int(i)
            t6 = t18
            var entry _goml_SubstEntry = vec_get__SubstEntry(subst, t6)
            var t7 string = entry.name
            var t8 bool = t7 == name
            if t8 {
                var t9 _goml_Typ = entry.ty
                var t10 _goml_Option__Typ = _goml_Option__Typ{
                    _p0: t9,
                    _tag: 1,
                }
                ref_set__Option__Typ(found, t10)
                var value bool = true
                ref_set__bool(done, value)
                continue
            } else {
                var t14 int
                var t17 int = ref_get__int(i)
                t14 = t17
                var t15 int = t14 - 1
                ref_set__int(i, t15)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    var t2 _goml_Option__Typ = ref_get__Option__Typ(found)
    return t2
}

func occurs(st _goml_CheckerState, tvr *_goml_ref_Tv, ty _goml_Typ) _goml_Result__unit__string {
    switch _goml_enum_tag_Typ(ty) {
    case 0:
        var t0 *_goml_ref_Tv = ty._node._p0
        var t1 bool = ptr_eq__Tv(tvr, t0)
        if t1 {
            var t2 _goml_Result__unit__string = _goml_Result__unit__string{
                _p0: "occurs check",
                _tag: 1,
            }
            return t2
        } else {
            var t3 _goml_Tv
            var t17 _goml_Tv = ref_get__Tv(t0)
            t3 = t17
            switch t3.(type) {
            case _goml_Unbound:
                var t4 string = t3.(_goml_Unbound)._0
                var t5 int32 = t3.(_goml_Unbound)._1
                var t6 _goml_Tv
                var t14 _goml_Tv = ref_get__Tv(tvr)
                t6 = t14
                var t7 int32
                switch t6.(type) {
                case _goml_Unbound:
                    var t12 int32 = t6.(_goml_Unbound)._1
                    var t13 bool = t12 < t5
                    if t13 {
                        t7 = t12
                    } else {
                        t7 = t5
                    }
                default:
                    t7 = t5
                }
                var t8 _goml_Tv = _goml_Unbound{
                    _0: t4,
                    _1: t7,
                }
                ref_set__Tv(t0, t8)
                var t10 _goml_Result__unit__string = _goml_Result__unit__string{
                    _tag: 0,
                }
                return t10
            case _goml_Link:
                var t15 _goml_Typ = t3.(_goml_Link)._0
                var t16 _goml_Result__unit__string = occurs(st, tvr, t15)
                return t16
            default:
                panic("non-exhaustive match")
            }
        }
    case 2:
        var t18 _goml_Typ = ty._node._p2
        var t19 _goml_Typ = ty._node._p3
        var t20 _goml_Result__unit__string = occurs(st, tvr, t18)
        switch t20._tag {
        case 0:
            var t21 _goml_Result__unit__string = occurs(st, tvr, t19)
            return t21
        case 1:
            var t22 string = t20._p0
            var t23 _goml_Result__unit__string = _goml_Result__unit__string{
                _p0: t22,
                _tag: 1,
            }
            return t23
        default:
            panic("non-exhaustive match")
        }
    default:
        var t24 _goml_Result__unit__string = _goml_Result__unit__string{
            _tag: 0,
        }
        return t24
    }
}

func unify(st _goml_CheckerState, t1 _goml_Typ, t2 _goml_Typ) _goml_Result__unit__string {
    switch _goml_enum_tag_Typ(t2) {
    case 0:
        var t0 *_goml_ref_Tv = t2._node._p0
        switch _goml_enum_tag_Typ(t1) {
        case 0:
            var t3 *_goml_ref_Tv = t1._node._p0
            var t4 bool = ptr_eq__Tv(t3, t0)
            if t4 {
                var t5 _goml_Result__unit__string = _goml_Result__unit__string{
                    _tag: 0,
                }
                return t5
            } else {
                var t6 _goml_Tv
                var t24 _goml_Tv = ref_get__Tv(t3)
                t6 = t24
                switch t6.(type) {
                case _goml_Unbound:
                    var t7 _goml_Tv
                    var t20 _goml_Tv = ref_get__Tv(t0)
                    t7 = t20
                    switch t7.(type) {
                    case _goml_Unbound:
                        var t8 _goml_Typ = _goml_Typ{
                            _node: &_goml_Typ_node{
                                _p0: t0,
                                _tag: 0,
                            },
                        }
                        var t9 _goml_Result__unit__string = occurs(st, t3, t8)
                        switch t9._tag {
                        case 0:
                            var t10 _goml_Typ = _goml_Typ{
                                _node: &_goml_Typ_node{
                                    _p0: t0,
                                    _tag: 0,
                                },
                            }
                            var t11 _goml_Tv = _goml_Link{
                                _0: t10,
                            }
                            ref_set__Tv(t3, t11)
                            var t13 _goml_Result__unit__string = _goml_Result__unit__string{
                                _tag: 0,
                            }
                            return t13
                        case 1:
                            var t15 string = t9._p0
                            var t16 _goml_Result__unit__string = _goml_Result__unit__string{
                                _p0: t15,
                                _tag: 1,
                            }
                            return t16
                        default:
                            panic("non-exhaustive match")
                        }
                    case _goml_Link:
                        var t17 _goml_Typ = t7.(_goml_Link)._0
                        var t18 _goml_Typ = _goml_Typ{
                            _node: &_goml_Typ_node{
                                _p0: t3,
                                _tag: 0,
                            },
                        }
                        var t19 _goml_Result__unit__string = unify(st, t18, t17)
                        return t19
                    default:
                        panic("non-exhaustive match")
                    }
                case _goml_Link:
                    var t21 _goml_Typ = t6.(_goml_Link)._0
                    var t22 _goml_Typ = _goml_Typ{
                        _node: &_goml_Typ_node{
                            _p0: t0,
                            _tag: 0,
                        },
                    }
                    var t23 _goml_Result__unit__string = unify(st, t21, t22)
                    return t23
                default:
                    panic("non-exhaustive match")
                }
            }
        default:
            var t25 _goml_Tv
            var t35 _goml_Tv = ref_get__Tv(t0)
            t25 = t35
            switch t25.(type) {
            case _goml_Unbound:
                var t26 _goml_Result__unit__string = occurs(st, t0, t1)
                switch t26._tag {
                case 0:
                    var t27 _goml_Tv = _goml_Link{
                        _0: t1,
                    }
                    ref_set__Tv(t0, t27)
                    var t29 _goml_Result__unit__string = _goml_Result__unit__string{
                        _tag: 0,
                    }
                    return t29
                case 1:
                    var t31 string = t26._p0
                    var t32 _goml_Result__unit__string = _goml_Result__unit__string{
                        _p0: t31,
                        _tag: 1,
                    }
                    return t32
                default:
                    panic("non-exhaustive match")
                }
            case _goml_Link:
                var t33 _goml_Typ = t25.(_goml_Link)._0
                var t34 _goml_Result__unit__string = unify(st, t1, t33)
                return t34
            default:
                panic("non-exhaustive match")
            }
        }
    case 2:
        var t36 _goml_Typ = t2._node._p2
        var t37 _goml_Typ = t2._node._p3
        switch _goml_enum_tag_Typ(t1) {
        case 0:
            var t38 *_goml_ref_Tv = t1._node._p0
            var t39 _goml_Tv
            var t49 _goml_Tv = ref_get__Tv(t38)
            t39 = t49
            switch t39.(type) {
            case _goml_Unbound:
                var t40 _goml_Result__unit__string = occurs(st, t38, t2)
                switch t40._tag {
                case 0:
                    var t41 _goml_Tv = _goml_Link{
                        _0: t2,
                    }
                    ref_set__Tv(t38, t41)
                    var t43 _goml_Result__unit__string = _goml_Result__unit__string{
                        _tag: 0,
                    }
                    return t43
                case 1:
                    var t45 string = t40._p0
                    var t46 _goml_Result__unit__string = _goml_Result__unit__string{
                        _p0: t45,
                        _tag: 1,
                    }
                    return t46
                default:
                    panic("non-exhaustive match")
                }
            case _goml_Link:
                var t47 _goml_Typ = t39.(_goml_Link)._0
                var t48 _goml_Result__unit__string = unify(st, t47, t2)
                return t48
            default:
                panic("non-exhaustive match")
            }
        case 2:
            var t50 _goml_Typ = t1._node._p2
            var t51 _goml_Typ = t1._node._p3
            var t52 _goml_Result__unit__string = unify(st, t50, t36)
            switch t52._tag {
            case 0:
                var t53 _goml_Result__unit__string = unify(st, t51, t37)
                return t53
            case 1:
                var t54 string = t52._p0
                var t55 _goml_Result__unit__string = _goml_Result__unit__string{
                    _p0: t54,
                    _tag: 1,
                }
                return t55
            default:
                panic("non-exhaustive match")
            }
        default:
            var t56 _goml_Result__unit__string = _goml_Result__unit__string{
                _p0: "unify error",
                _tag: 1,
            }
            return t56
        }
    default:
        switch _goml_enum_tag_Typ(t1) {
        case 0:
            var t57 *_goml_ref_Tv = t1._node._p0
            var t58 _goml_Tv
            var t68 _goml_Tv = ref_get__Tv(t57)
            t58 = t68
            switch t58.(type) {
            case _goml_Unbound:
                var t59 _goml_Result__unit__string = occurs(st, t57, t2)
                switch t59._tag {
                case 0:
                    var t60 _goml_Tv = _goml_Link{
                        _0: t2,
                    }
                    ref_set__Tv(t57, t60)
                    var t62 _goml_Result__unit__string = _goml_Result__unit__string{
                        _tag: 0,
                    }
                    return t62
                case 1:
                    var t64 string = t59._p0
                    var t65 _goml_Result__unit__string = _goml_Result__unit__string{
                        _p0: t64,
                        _tag: 1,
                    }
                    return t65
                default:
                    panic("non-exhaustive match")
                }
            case _goml_Link:
                var t66 _goml_Typ = t58.(_goml_Link)._0
                var t67 _goml_Result__unit__string = unify(st, t66, t2)
                return t67
            default:
                panic("non-exhaustive match")
            }
        default:
            var t69 _goml_Result__unit__string = _goml_Result__unit__string{
                _p0: "unify error",
                _tag: 1,
            }
            return t69
        }
    }
}

func gen(st _goml_CheckerState, ty _goml_Typ) _goml_Typ {
    switch _goml_enum_tag_Typ(ty) {
    case 0:
        var t0 *_goml_ref_Tv = ty._node._p0
        var t1 _goml_Tv
        var t11 _goml_Tv = ref_get__Tv(t0)
        t1 = t11
        switch t1.(type) {
        case _goml_Unbound:
            var t2 string = t1.(_goml_Unbound)._0
            var t3 int32 = t1.(_goml_Unbound)._1
            var t4 *_goml_ref_int32 = st.current_level
            var cur int32
            var t8 int32 = ref_get__int32(t4)
            cur = t8
            var t5 bool = t3 > cur
            if t5 {
                var t6 _goml_Typ = _goml_Typ{
                    _node: &_goml_Typ_node{
                        _p1: t2,
                        _tag: 1,
                    },
                }
                return t6
            } else {
                var t7 _goml_Typ = _goml_Typ{
                    _node: &_goml_Typ_node{
                        _p0: t0,
                        _tag: 0,
                    },
                }
                return t7
            }
        case _goml_Link:
            var t9 _goml_Typ = t1.(_goml_Link)._0
            var t10 _goml_Typ = gen(st, t9)
            return t10
        default:
            panic("non-exhaustive match")
        }
    case 2:
        var t12 _goml_Typ = ty._node._p2
        var t13 _goml_Typ = ty._node._p3
        var t14 _goml_Typ = gen(st, t12)
        var t15 _goml_Typ = gen(st, t13)
        var t16 _goml_Typ = _goml_Typ{
            _node: &_goml_Typ_node{
                _p2: t14,
                _p3: t15,
                _tag: 2,
            },
        }
        return t16
    default:
        return ty
    }
}

func inst_loop(st _goml_CheckerState, subst *_goml_vec_SubstEntry, ty _goml_Typ) _goml_Tuple2_Typ_Vec_SubstEntry {
    switch _goml_enum_tag_Typ(ty) {
    case 0:
        var t0 *_goml_ref_Tv = ty._node._p0
        var t1 _goml_Tv
        var t6 _goml_Tv = ref_get__Tv(t0)
        t1 = t6
        switch t1.(type) {
        case _goml_Link:
            var t2 _goml_Typ = t1.(_goml_Link)._0
            var t3 _goml_Tuple2_Typ_Vec_SubstEntry = inst_loop(st, subst, t2)
            return t3
        default:
            var t4 _goml_Typ = _goml_Typ{
                _node: &_goml_Typ_node{
                    _p0: t0,
                    _tag: 0,
                },
            }
            var t5 _goml_Tuple2_Typ_Vec_SubstEntry = _goml_Tuple2_Typ_Vec_SubstEntry{
                _0: t4,
                _1: subst,
            }
            return t5
        }
    case 1:
        var t7 string = ty._node._p1
        var t8 _goml_Option__Typ = subst_lookup(subst, t7)
        switch t8._tag {
        case 0:
            var tv _goml_Typ
            var name string = gensym(st)
            var t11 *_goml_ref_int32 = st.current_level
            var level int32 = _goml_Ref_i32_get(t11)
            var t12 _goml_Tv = _goml_Unbound{
                _0: name,
                _1: level,
            }
            var t13 *_goml_ref_Tv = _goml_Ref_Tv_new(t12)
            var t14 _goml_Typ = _goml_Typ{
                _node: &_goml_Typ_node{
                    _p0: t13,
                    _tag: 0,
                },
            }
            tv = t14
            var t9 _goml_SubstEntry = _goml_SubstEntry{
                name: t7,
                ty: tv,
            }
            var new_subst *_goml_vec_SubstEntry = _goml_Vec_SubstEntry_pushed(subst, t9)
            var t10 _goml_Tuple2_Typ_Vec_SubstEntry = _goml_Tuple2_Typ_Vec_SubstEntry{
                _0: tv,
                _1: new_subst,
            }
            return t10
        case 1:
            var t15 _goml_Typ = t8._p0
            var t16 _goml_Tuple2_Typ_Vec_SubstEntry = _goml_Tuple2_Typ_Vec_SubstEntry{
                _0: t15,
                _1: subst,
            }
            return t16
        default:
            panic("non-exhaustive match")
        }
    case 2:
        var t17 _goml_Typ = ty._node._p2
        var t18 _goml_Typ = ty._node._p3
        var t19 _goml_Tuple2_Typ_Vec_SubstEntry = inst_loop(st, subst, t17)
        var t20 _goml_Typ = t19._0
        var t21 *_goml_vec_SubstEntry = t19._1
        var t22 _goml_Tuple2_Typ_Vec_SubstEntry = inst_loop(st, t21, t18)
        var t23 _goml_Typ = t22._0
        var t24 *_goml_vec_SubstEntry = t22._1
        var t25 _goml_Typ = _goml_Typ{
            _node: &_goml_Typ_node{
                _p2: t20,
                _p3: t23,
                _tag: 2,
            },
        }
        var t26 _goml_Tuple2_Typ_Vec_SubstEntry = _goml_Tuple2_Typ_Vec_SubstEntry{
            _0: t25,
            _1: t24,
        }
        return t26
    default:
        panic("non-exhaustive match")
    }
}

func typeof(st _goml_CheckerState, env *_goml_vec_EnvEntry, e _goml_Exp) _goml_Result__Typ__string {
    switch _goml_enum_tag_Exp(e) {
    case 0:
        var t0 string = e._node._p0
        var t1 _goml_Option__Typ = env_lookup(env, t0)
        switch t1._tag {
        case 0:
            var t2 _goml_Result__Typ__string = _goml_Result__Typ__string{
                _p1: "unbound var",
                _tag: 1,
            }
            return t2
        case 1:
            var t3 _goml_Typ = t1._p0
            var t4 _goml_Typ
            var subst0 *_goml_vec_SubstEntry = _goml_Vec_SubstEntry_new()
            var t6 _goml_Tuple2_Typ_Vec_SubstEntry = inst_loop(st, subst0, t3)
            var t7 _goml_Typ = t6._0
            t4 = t7
            var t5 _goml_Result__Typ__string = _goml_Result__Typ__string{
                _p0: t4,
                _tag: 0,
            }
            return t5
        default:
            panic("non-exhaustive match")
        }
    case 1:
        var t8 _goml_Exp = e._node._p1
        var t9 _goml_Exp = e._node._p2
        var t10 _goml_Result__Typ__string = typeof(st, env, t8)
        switch t10._tag {
        case 0:
            var t11 _goml_Typ = t10._p0
            var t12 _goml_Result__Typ__string = typeof(st, env, t9)
            switch t12._tag {
            case 0:
                var t13 _goml_Typ = t12._p0
                var ty_res _goml_Typ
                var name string = gensym(st)
                var t18 *_goml_ref_int32 = st.current_level
                var level int32 = _goml_Ref_i32_get(t18)
                var t19 _goml_Tv = _goml_Unbound{
                    _0: name,
                    _1: level,
                }
                var t20 *_goml_ref_Tv = _goml_Ref_Tv_new(t19)
                var t21 _goml_Typ = _goml_Typ{
                    _node: &_goml_Typ_node{
                        _p0: t20,
                        _tag: 0,
                    },
                }
                ty_res = t21
                var arrow _goml_Typ = _goml_Typ{
                    _node: &_goml_Typ_node{
                        _p2: t13,
                        _p3: ty_res,
                        _tag: 2,
                    },
                }
                var t14 _goml_Result__unit__string = unify(st, t11, arrow)
                switch t14._tag {
                case 0:
                    var t15 _goml_Result__Typ__string = _goml_Result__Typ__string{
                        _p0: ty_res,
                        _tag: 0,
                    }
                    return t15
                case 1:
                    var t16 string = t14._p0
                    var t17 _goml_Result__Typ__string = _goml_Result__Typ__string{
                        _p1: t16,
                        _tag: 1,
                    }
                    return t17
                default:
                    panic("non-exhaustive match")
                }
            case 1:
                var t22 string = t12._p1
                var t23 _goml_Result__Typ__string = _goml_Result__Typ__string{
                    _p1: t22,
                    _tag: 1,
                }
                return t23
            default:
                panic("non-exhaustive match")
            }
        case 1:
            var t24 string = t10._p1
            var t25 _goml_Result__Typ__string = _goml_Result__Typ__string{
                _p1: t24,
                _tag: 1,
            }
            return t25
        default:
            panic("non-exhaustive match")
        }
    case 2:
        var t26 string = e._node._p0
        var t27 _goml_Exp = e._node._p1
        var ty_x _goml_Typ
        var name_1 string = gensym(st)
        var t35 *_goml_ref_int32 = st.current_level
        var level_1 int32 = _goml_Ref_i32_get(t35)
        var t36 _goml_Tv = _goml_Unbound{
            _0: name_1,
            _1: level_1,
        }
        var t37 *_goml_ref_Tv = _goml_Ref_Tv_new(t36)
        var t38 _goml_Typ = _goml_Typ{
            _node: &_goml_Typ_node{
                _p0: t37,
                _tag: 0,
            },
        }
        ty_x = t38
        var t28 _goml_EnvEntry = _goml_EnvEntry{
            name: t26,
            ty: ty_x,
        }
        var env2 *_goml_vec_EnvEntry = _goml_Vec_EnvEntry_pushed(env, t28)
        var t29 _goml_Result__Typ__string = typeof(st, env2, t27)
        switch t29._tag {
        case 0:
            var t30 _goml_Typ = t29._p0
            var t31 _goml_Typ = _goml_Typ{
                _node: &_goml_Typ_node{
                    _p2: ty_x,
                    _p3: t30,
                    _tag: 2,
                },
            }
            var t32 _goml_Result__Typ__string = _goml_Result__Typ__string{
                _p0: t31,
                _tag: 0,
            }
            return t32
        case 1:
            var t33 string = t29._p1
            var t34 _goml_Result__Typ__string = _goml_Result__Typ__string{
                _p1: t33,
                _tag: 1,
            }
            return t34
        default:
            panic("non-exhaustive match")
        }
    case 3:
        var t39 string = e._node._p0
        var t40 _goml_Exp = e._node._p1
        var t41 _goml_Exp = e._node._p2
        var t52 *_goml_ref_int32 = st.current_level
        var l_1 int32 = _goml_Ref_i32_get(t52)
        var t53 *_goml_ref_int32 = st.current_level
        var t54 int32 = l_1 + 1
        _goml_Ref_i32_set(t53, t54)
        var ty_e _goml_Result__Typ__string = typeof(st, env, t40)
        var t48 *_goml_ref_int32 = st.current_level
        var l int32 = _goml_Ref_i32_get(t48)
        var t49 *_goml_ref_int32 = st.current_level
        var t50 int32 = l - 1
        _goml_Ref_i32_set(t49, t50)
        switch ty_e._tag {
        case 0:
            var t42 _goml_Typ = ty_e._p0
            var t43 _goml_Typ = gen(st, t42)
            var t44 _goml_EnvEntry = _goml_EnvEntry{
                name: t39,
                ty: t43,
            }
            var env2_1 *_goml_vec_EnvEntry = _goml_Vec_EnvEntry_pushed(env, t44)
            var t45 _goml_Result__Typ__string = typeof(st, env2_1, t41)
            return t45
        case 1:
            var t46 string = ty_e._p1
            var t47 _goml_Result__Typ__string = _goml_Result__Typ__string{
                _p1: t46,
                _tag: 1,
            }
            return t47
        default:
            panic("non-exhaustive match")
        }
    default:
        panic("non-exhaustive match")
    }
}

func exp_var(name string) _goml_Exp {
    var t0 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name,
            _tag: 0,
        },
    }
    return t0
}

func exp_lam(name string, body _goml_Exp) _goml_Exp {
    var t0 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name,
            _p1: body,
            _tag: 2,
        },
    }
    return t0
}

func exp_app(a _goml_Exp, b _goml_Exp) _goml_Exp {
    var t0 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p1: a,
            _p2: b,
            _tag: 1,
        },
    }
    return t0
}

func exp_let(name string, a _goml_Exp, b _goml_Exp) _goml_Exp {
    var t0 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name,
            _p1: a,
            _p2: b,
            _tag: 3,
        },
    }
    return t0
}

func show_result(label string, res _goml_Result__Typ__string) struct{} {
    switch res._tag {
    case 0:
        var t0 _goml_Typ = res._p0
        var t1 string = label + ": "
        var t2 string = typ_to_string(t0)
        var t3 string = t1 + t2
        var t4 string = _goml_ToString_string_to_string(t3)
        _goml_runtime_core_string_println(t4)
        return struct{}{}
    case 1:
        var t6 string = res._p1
        var t7 string = label + ": "
        var t8 string = t7 + t6
        var t9 string = _goml_ToString_string_to_string(t8)
        _goml_runtime_core_string_println(t9)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var st _goml_CheckerState = state_new()
    var t0 _goml_Exp = exp_var("x")
    var id _goml_Exp = exp_lam("x", t0)
    var t1 _goml_Exp = exp_var("x")
    var t2 _goml_Exp = exp_var("y")
    var t3 _goml_Exp = exp_app(t1, t2)
    var t4 _goml_Exp = exp_lam("y", t3)
    var c1 _goml_Exp = exp_lam("x", t4)
    reset_type_variables(st)
    var t5 *_goml_vec_EnvEntry = env_empty()
    var t6 _goml_Result__Typ__string = typeof(st, t5, id)
    show_result("id", t6)
    reset_type_variables(st)
    var t7 *_goml_vec_EnvEntry = env_empty()
    var t8 _goml_Result__Typ__string = typeof(st, t7, c1)
    show_result("c1", t8)
    reset_type_variables(st)
    var t9 *_goml_vec_EnvEntry = env_empty()
    var t10 _goml_Exp = exp_var("x")
    var t11 _goml_Exp = exp_let("x", c1, t10)
    var t12 _goml_Result__Typ__string = typeof(st, t9, t11)
    show_result("let_x_c1_x", t12)
    reset_type_variables(st)
    var t13 *_goml_vec_EnvEntry = env_empty()
    var t14 _goml_Exp = exp_var("z")
    var t15 _goml_Exp = exp_lam("z", t14)
    var t16 _goml_Exp = exp_var("y")
    var t17 _goml_Exp = exp_let("y", t15, t16)
    var t18 _goml_Result__Typ__string = typeof(st, t13, t17)
    show_result("let_y_id_y", t18)
    reset_type_variables(st)
    var t19 *_goml_vec_EnvEntry = env_empty()
    var t20 _goml_Exp = exp_var("z")
    var t21 _goml_Exp = exp_lam("z", t20)
    var t22 _goml_Exp = exp_var("y")
    var t23 _goml_Exp = exp_let("y", t21, t22)
    var t24 _goml_Exp = exp_lam("x", t23)
    var t25 _goml_Result__Typ__string = typeof(st, t19, t24)
    show_result("lam_x_let_y_id_y", t25)
    reset_type_variables(st)
    var t26 *_goml_vec_EnvEntry = env_empty()
    var t27 _goml_Exp = exp_var("z")
    var t28 _goml_Exp = exp_lam("z", t27)
    var t29 _goml_Exp = exp_var("y")
    var t30 _goml_Exp = exp_var("x")
    var t31 _goml_Exp = exp_app(t29, t30)
    var t32 _goml_Exp = exp_let("y", t28, t31)
    var t33 _goml_Exp = exp_lam("x", t32)
    var t34 _goml_Result__Typ__string = typeof(st, t26, t33)
    show_result("lam_x_let_y_id_yx", t34)
    reset_type_variables(st)
    var t35 *_goml_vec_EnvEntry = env_empty()
    var t36 _goml_Exp = exp_var("x")
    var t37 _goml_Exp = exp_var("x")
    var t38 _goml_Exp = exp_app(t36, t37)
    var t39 _goml_Exp = exp_lam("x", t38)
    var t40 _goml_Result__Typ__string = typeof(st, t35, t39)
    show_result("self_apply", t40)
    reset_type_variables(st)
    var t41 *_goml_vec_EnvEntry = env_empty()
    var t42 _goml_Exp = exp_var("x")
    var t43 _goml_Exp = exp_var("x")
    var t44 _goml_Exp = exp_let("x", t42, t43)
    var t45 _goml_Result__Typ__string = typeof(st, t41, t44)
    show_result("unbound_var", t45)
    reset_type_variables(st)
    var t46 *_goml_vec_EnvEntry = env_empty()
    var t47 _goml_Exp = exp_var("y")
    var t48 _goml_Exp = exp_var("y")
    var t49 _goml_Exp = exp_var("z")
    var t50 _goml_Exp = exp_app(t48, t49)
    var t51 _goml_Exp = exp_lam("z", t50)
    var t52 _goml_Exp = exp_app(t47, t51)
    var t53 _goml_Exp = exp_lam("y", t52)
    var t54 _goml_Result__Typ__string = typeof(st, t46, t53)
    show_result("max_heiber", t54)
    reset_type_variables(st)
    var t55 *_goml_vec_EnvEntry = env_empty()
    var t56 _goml_Exp = exp_var("k")
    var t57 _goml_Exp = exp_var("k")
    var t58 _goml_Exp = exp_var("x")
    var t59 _goml_Exp = exp_app(t57, t58)
    var t60 _goml_Exp = exp_var("y")
    var t61 _goml_Exp = exp_app(t59, t60)
    var t62 _goml_Exp = exp_app(t56, t61)
    var t63 _goml_Exp = exp_var("k")
    var t64 _goml_Exp = exp_var("y")
    var t65 _goml_Exp = exp_app(t63, t64)
    var t66 _goml_Exp = exp_var("x")
    var t67 _goml_Exp = exp_app(t65, t66)
    var t68 _goml_Exp = exp_app(t62, t67)
    var t69 _goml_Exp = exp_lam("k", t68)
    var t70 _goml_Exp = exp_lam("y", t69)
    var t71 _goml_Exp = exp_lam("x", t70)
    var t72 _goml_Result__Typ__string = typeof(st, t55, t71)
    show_result("kirang", t72)
    reset_type_variables(st)
    var t73 *_goml_vec_EnvEntry = env_empty()
    var t74 _goml_Exp = exp_var("id")
    var t75 _goml_Exp = exp_var("id")
    var t76 _goml_Exp = exp_app(t74, t75)
    var t77 _goml_Exp = exp_let("id", id, t76)
    var t78 _goml_Result__Typ__string = typeof(st, t73, t77)
    show_result("let_id_idid", t78)
    reset_type_variables(st)
    var t79 *_goml_vec_EnvEntry = env_empty()
    var t80 _goml_Exp = exp_var("x")
    var t81 _goml_Exp = exp_app(t80, id)
    var t82 _goml_Exp = exp_var("z")
    var t83 _goml_Exp = exp_let("z", t81, t82)
    var t84 _goml_Exp = exp_var("y")
    var t85 _goml_Exp = exp_let("y", t83, t84)
    var t86 _goml_Exp = exp_let("x", c1, t85)
    var t87 _goml_Result__Typ__string = typeof(st, t79, t86)
    show_result("nested_lets", t87)
    reset_type_variables(st)
    var t88 *_goml_vec_EnvEntry = env_empty()
    var t89 _goml_Exp = exp_var("x")
    var t90 _goml_Exp = exp_var("y")
    var t91 _goml_Exp = exp_app(t89, t90)
    var t92 _goml_Exp = exp_var("y")
    var t93 _goml_Exp = exp_var("x")
    var t94 _goml_Exp = exp_app(t92, t93)
    var t95 _goml_Exp = exp_lam("x", t94)
    var t96 _goml_Exp = exp_let("x", t91, t95)
    var t97 _goml_Exp = exp_lam("y", t96)
    var t98 _goml_Exp = exp_lam("x", t97)
    var t99 _goml_Result__Typ__string = typeof(st, t88, t98)
    show_result("fun_x_fun_y_let_x_xy_fun_x_yx", t99)
    reset_type_variables(st)
    var t100 *_goml_vec_EnvEntry = env_empty()
    var t101 _goml_Exp = exp_var("x")
    var t102 _goml_Exp = exp_var("y")
    var t103 _goml_Exp = exp_let("y", t101, t102)
    var t104 _goml_Exp = exp_lam("x", t103)
    var t105 _goml_Result__Typ__string = typeof(st, t100, t104)
    show_result("sound_gen_1", t105)
    reset_type_variables(st)
    var t106 *_goml_vec_EnvEntry = env_empty()
    var t107 _goml_Exp = exp_var("x")
    var t108 _goml_Exp = exp_lam("z", t107)
    var t109 _goml_Exp = exp_var("y")
    var t110 _goml_Exp = exp_let("y", t108, t109)
    var t111 _goml_Exp = exp_lam("x", t110)
    var t112 _goml_Result__Typ__string = typeof(st, t106, t111)
    show_result("sound_gen_2", t112)
    reset_type_variables(st)
    var t113 *_goml_vec_EnvEntry = env_empty()
    var t114 _goml_Exp = exp_var("x")
    var t115 _goml_Exp = exp_var("z")
    var t116 _goml_Exp = exp_app(t114, t115)
    var t117 _goml_Exp = exp_lam("z", t116)
    var t118 _goml_Exp = exp_var("y")
    var t119 _goml_Exp = exp_let("y", t117, t118)
    var t120 _goml_Exp = exp_lam("x", t119)
    var t121 _goml_Result__Typ__string = typeof(st, t113, t120)
    show_result("sound_gen_3", t121)
    reset_type_variables(st)
    var t122 *_goml_vec_EnvEntry = env_empty()
    var t123 _goml_Exp = exp_var("x")
    var t124 _goml_Exp = exp_var("y")
    var t125 _goml_Exp = exp_app(t123, t124)
    var t126 _goml_Exp = exp_var("x")
    var t127 _goml_Exp = exp_var("y")
    var t128 _goml_Exp = exp_app(t126, t127)
    var t129 _goml_Exp = exp_let("x", t125, t128)
    var t130 _goml_Exp = exp_lam("y", t129)
    var t131 _goml_Exp = exp_lam("x", t130)
    var t132 _goml_Result__Typ__string = typeof(st, t122, t131)
    show_result("double_apply", t132)
    reset_type_variables(st)
    var t133 *_goml_vec_EnvEntry = env_empty()
    var t134 _goml_Exp = exp_var("x")
    var t135 _goml_Exp = exp_var("y")
    var t136 _goml_Exp = exp_var("y")
    var t137 _goml_Exp
    var t176 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p1: t135,
            _p2: t136,
            _tag: 1,
        },
    }
    t137 = t176
    var t138 _goml_Exp
    var name_7 string = "y"
    var t175 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name_7,
            _p1: t134,
            _p2: t137,
            _tag: 3,
        },
    }
    t138 = t175
    var t139 _goml_Exp
    var name_6 string = "x"
    var t174 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name_6,
            _p1: t138,
            _tag: 2,
        },
    }
    t139 = t174
    var t140 _goml_Result__Typ__string = typeof(st, t133, t139)
    show_result("sound_gen_occurs", t140)
    var t172 *_goml_ref_int32 = st.gensym_counter
    _goml_Ref_i32_set(t172, 0)
    var t141 *_goml_vec_EnvEntry
    var env *_goml_vec_EnvEntry = _goml_Vec_EnvEntry_new()
    t141 = env
    var t142 _goml_Exp
    var name_5 string = "x"
    var t171 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name_5,
            _tag: 0,
        },
    }
    t142 = t171
    var t143 _goml_Exp
    var t170 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p1: t142,
            _p2: id,
            _tag: 1,
        },
    }
    t143 = t170
    var t144 _goml_Exp
    var name_4 string = "z"
    var t169 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name_4,
            _tag: 0,
        },
    }
    t144 = t169
    var t145 _goml_Exp
    var name_3 string = "z"
    var t168 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name_3,
            _p1: t143,
            _p2: t144,
            _tag: 3,
        },
    }
    t145 = t168
    var t146 _goml_Exp
    var name_2 string = "y"
    var t167 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name_2,
            _tag: 0,
        },
    }
    t146 = t167
    var t147 _goml_Exp
    var name_1 string = "y"
    var t166 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name_1,
            _p1: t145,
            _p2: t146,
            _tag: 3,
        },
    }
    t147 = t166
    var t148 _goml_Exp
    var name string = "x"
    var t165 _goml_Exp = _goml_Exp{
        _node: &_goml_Exp_node{
            _p0: name,
            _p1: t147,
            _tag: 2,
        },
    }
    t148 = t165
    var t149 _goml_Result__Typ__string = typeof(st, t141, t148)
    var label string = "fun_x_let_y_let_z_x_id_z_y"
    switch t149._tag {
    case 0:
        var t156 _goml_Typ = t149._p0
        var t157 string = label + ": "
        var t158 string = typ_to_string(t156)
        var t159 string = t157 + t158
        println__T_string(t159)
    case 1:
        var t161 string = t149._p1
        var t162 string = label + ": "
        var t163 string = t162 + t161
        println__T_string(t163)
    default:
        panic("non-exhaustive match")
    }
    var value_2 string = ""
    var t154 string = _goml_ToString_string_to_string(value_2)
    _goml_runtime_core_string_println(t154)
    var value_1 string = "All Done"
    var t152 string = _goml_ToString_string_to_string(value_1)
    _goml_runtime_core_string_println(t152)
    var value string = ""
    var t150 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t150)
    return struct{}{}
}

func _goml_Ref_i32_set(self *_goml_ref_int32, value int32) struct{} {
    ref_set__int32(self, value)
    return struct{}{}
}

func _goml_Ref_i32_get(self *_goml_ref_int32) int32 {
    var t0 int32 = ref_get__int32(self)
    return t0
}

func _goml_Ref_Tv_new(value _goml_Tv) *_goml_ref_Tv {
    var t0 *_goml_ref_Tv = ref__Tv(value)
    return t0
}

func _goml_Vec_EnvEntry_new() *_goml_vec_EnvEntry {
    var t0 *_goml_vec_EnvEntry = vec_new__EnvEntry()
    return t0
}

func _goml_Vec_SubstEntry_pushed(self *_goml_vec_SubstEntry, elem _goml_SubstEntry) *_goml_vec_SubstEntry {
    var t0 int
    var t11 int = vec_len__SubstEntry(self)
    t0 = t11
    var t1 int = t0 + 1
    var result *_goml_vec_SubstEntry
    var t10 *_goml_vec_SubstEntry = vec_with_capacity__SubstEntry(t1)
    result = t10
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t9 int = vec_len__SubstEntry(self)
        t3 = t9
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_SubstEntry = vec_get__SubstEntry(self, index)
            vec_push__SubstEntry(result, t5)
            var compound_old int = index
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            index = t6
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__SubstEntry(result, elem)
    return result
}

func _goml_Vec_SubstEntry_new() *_goml_vec_SubstEntry {
    var t0 *_goml_vec_SubstEntry = vec_new__SubstEntry()
    return t0
}

func _goml_Vec_EnvEntry_pushed(self *_goml_vec_EnvEntry, elem _goml_EnvEntry) *_goml_vec_EnvEntry {
    var t0 int
    var t11 int = vec_len__EnvEntry(self)
    t0 = t11
    var t1 int = t0 + 1
    var result *_goml_vec_EnvEntry
    var t10 *_goml_vec_EnvEntry = vec_with_capacity__EnvEntry(t1)
    result = t10
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t9 int = vec_len__EnvEntry(self)
        t3 = t9
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_EnvEntry = vec_get__EnvEntry(self, index)
            vec_push__EnvEntry(result, t5)
            var compound_old int = index
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            index = t6
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__EnvEntry(result, elem)
    return result
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func char_to_string_1(value rune) string {
    var t0 uint32 = uint32(rune(value))
    var t1 bool
    var t4 bool = t0 <= 1114111
    if t4 {
        var t5 bool = t0 >= 55296
        var t6 bool
        if t5 {
            var t8 bool = t0 <= 57343
            t6 = t8
        } else {
            t6 = false
        }
        var t7 bool = !t6
        t1 = t7
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_char_to_string(value)
        return t2
    } else {
        _goml_runtime_core_string_get("", -1)
        return ""
    }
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

func _goml_ToString_string_to_string(self string) string {
    return self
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
