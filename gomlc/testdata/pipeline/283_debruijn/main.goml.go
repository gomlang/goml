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

type closure_env_lift_substitution_0 struct {
    sigma func(int) _goml_Term
}

type closure_env_beta_substitution_0 struct {
    argument _goml_Term
}

type closure_env_main_0 struct {}

type closure_env_main_1 struct {}

type _goml_Ordering uint8

type _goml_Named struct {
    _node *_goml_Named_node
}

type _goml_Named_node struct {
    _p0 string
    _p1 _goml_Named
    _p2 _goml_Named
    _tag uint8
}

func _goml_enum_tag_Named(value _goml_Named) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

type _goml_Term struct {
    _node *_goml_Term_node
}

type _goml_Term_node struct {
    _p0 int
    _p1 _goml_Term
    _p2 _goml_Term
    _tag uint8
}

func _goml_enum_tag_Term(value _goml_Term) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

type _goml_Context struct {
    _node *_goml_Context_node
}

type _goml_Context_node struct {
    _p0 string
    _p1 _goml_Context
    _tag uint8
}

func _goml_enum_tag_Context(value _goml_Context) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

type _goml_Result__isize__string struct {
    _p1 string
    _p0 int
    _tag uint8
}

type _goml_Result__Term__string struct {
    _p1 string
    _p0 _goml_Term
    _tag uint8
}

func _goml_PartialEq_Term_eq(self _goml_Term, other _goml_Term) bool {
    switch _goml_enum_tag_Term(other) {
    case 0:
        var t0 int = other._node._p0
        switch _goml_enum_tag_Term(self) {
        case 0:
            var t1 int = self._node._p0
            var t2 bool = t1 == t0
            return t2
        default:
            return false
        }
    case 1:
        var t3 _goml_Term = other._node._p1
        switch _goml_enum_tag_Term(self) {
        case 1:
            var t4 _goml_Term = self._node._p1
            var t5 bool = _goml_PartialEq_Term_eq(t4, t3)
            return t5
        default:
            return false
        }
    case 2:
        var t6 _goml_Term = other._node._p1
        var t7 _goml_Term = other._node._p2
        switch _goml_enum_tag_Term(self) {
        case 2:
            var t8 _goml_Term = self._node._p1
            var t9 _goml_Term = self._node._p2
            var t10 bool = _goml_PartialEq_Term_eq(t8, t6)
            if t10 {
                var t11 bool = _goml_PartialEq_Term_eq(t9, t7)
                return t11
            } else {
                return false
            }
        default:
            return false
        }
    default:
        panic("non-exhaustive match")
    }
}

func lookup(name string, context _goml_Context) _goml_Result__isize__string {
    switch _goml_enum_tag_Context(context) {
    case 0:
        var t0 string = "unbound variable: " + name
        var t1 _goml_Result__isize__string = _goml_Result__isize__string{
            _p1: t0,
            _tag: 1,
        }
        return t1
    case 1:
        var t2 string = context._node._p0
        var t3 _goml_Context = context._node._p1
        var t4 bool = name == t2
        if t4 {
            var t5 _goml_Result__isize__string = _goml_Result__isize__string{
                _p0: 0,
                _tag: 0,
            }
            return t5
        } else {
            var t6 _goml_Result__isize__string = lookup(name, t3)
            var t7 int
            switch t6._tag {
            case 0:
                var t10 int = t6._p0
                t7 = t10
            case 1:
                var t11 string = t6._p1
                var t12 _goml_Result__isize__string = _goml_Result__isize__string{
                    _p1: t11,
                    _tag: 1,
                }
                return t12
            default:
                panic("non-exhaustive match")
            }
            var t8 int = t7 + 1
            var t9 _goml_Result__isize__string = _goml_Result__isize__string{
                _p0: t8,
                _tag: 0,
            }
            return t9
        }
    default:
        panic("non-exhaustive match")
    }
}

func translate(term _goml_Named, context _goml_Context) _goml_Result__Term__string {
    switch _goml_enum_tag_Named(term) {
    case 0:
        var t0 string = term._node._p0
        var t1 _goml_Result__isize__string = lookup(t0, context)
        var t2 int
        switch t1._tag {
        case 0:
            var t5 int = t1._p0
            t2 = t5
        case 1:
            var t6 string = t1._p1
            var t7 _goml_Result__Term__string = _goml_Result__Term__string{
                _p1: t6,
                _tag: 1,
            }
            return t7
        default:
            panic("non-exhaustive match")
        }
        var t3 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p0: t2,
                _tag: 0,
            },
        }
        var t4 _goml_Result__Term__string = _goml_Result__Term__string{
            _p0: t3,
            _tag: 0,
        }
        return t4
    case 1:
        var t8 string = term._node._p0
        var t9 _goml_Named = term._node._p1
        var t10 _goml_Context = _goml_Context{
            _node: &_goml_Context_node{
                _p0: t8,
                _p1: context,
                _tag: 1,
            },
        }
        var t11 _goml_Result__Term__string = translate(t9, t10)
        var t12 _goml_Term
        switch t11._tag {
        case 0:
            var t15 _goml_Term = t11._p0
            t12 = t15
        case 1:
            var t16 string = t11._p1
            var t17 _goml_Result__Term__string = _goml_Result__Term__string{
                _p1: t16,
                _tag: 1,
            }
            return t17
        default:
            panic("non-exhaustive match")
        }
        var t13 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p1: t12,
                _tag: 1,
            },
        }
        var t14 _goml_Result__Term__string = _goml_Result__Term__string{
            _p0: t13,
            _tag: 0,
        }
        return t14
    case 2:
        var t18 _goml_Named = term._node._p1
        var t19 _goml_Named = term._node._p2
        var t20 _goml_Result__Term__string = translate(t18, context)
        var t21 _goml_Term
        switch t20._tag {
        case 0:
            var t29 _goml_Term = t20._p0
            t21 = t29
        case 1:
            var t30 string = t20._p1
            var t31 _goml_Result__Term__string = _goml_Result__Term__string{
                _p1: t30,
                _tag: 1,
            }
            return t31
        default:
            panic("non-exhaustive match")
        }
        var t22 _goml_Result__Term__string = translate(t19, context)
        var t23 _goml_Term
        switch t22._tag {
        case 0:
            var t26 _goml_Term = t22._p0
            t23 = t26
        case 1:
            var t27 string = t22._p1
            var t28 _goml_Result__Term__string = _goml_Result__Term__string{
                _p1: t27,
                _tag: 1,
            }
            return t28
        default:
            panic("non-exhaustive match")
        }
        var t24 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p1: t21,
                _p2: t23,
                _tag: 2,
            },
        }
        var t25 _goml_Result__Term__string = _goml_Result__Term__string{
            _p0: t24,
            _tag: 0,
        }
        return t25
    default:
        panic("non-exhaustive match")
    }
}

func render(term _goml_Term) string {
    switch _goml_enum_tag_Term(term) {
    case 0:
        var t0 int = term._node._p0
        var t1 string = __goml_builtin_int_to_string(t0)
        return t1
    case 1:
        var t2 _goml_Term = term._node._p1
        var t3 string = render(t2)
        var t4 string = "(lambda " + t3
        var t5 string = t4 + ")"
        return t5
    case 2:
        var t6 _goml_Term = term._node._p1
        var t7 _goml_Term = term._node._p2
        var t8 string = render(t6)
        var t9 string = "(" + t8
        var t10 string = t9 + " "
        var t11 string = render(t7)
        var t12 string = t10 + t11
        var t13 string = t12 + ")"
        return t13
    default:
        panic("non-exhaustive match")
    }
}

func well_scoped(term _goml_Term, size int) bool {
    switch _goml_enum_tag_Term(term) {
    case 0:
        var t0 int = term._node._p0
        var t1 bool = t0 >= 0
        if t1 {
            var t2 bool = t0 < size
            return t2
        } else {
            return false
        }
    case 1:
        var t3 _goml_Term = term._node._p1
        var t4 int = size + 1
        var t5 bool = well_scoped(t3, t4)
        return t5
    case 2:
        var t6 _goml_Term = term._node._p1
        var t7 _goml_Term = term._node._p2
        var t8 bool = well_scoped(t6, size)
        if t8 {
            var t9 bool = well_scoped(t7, size)
            return t9
        } else {
            return false
        }
    default:
        panic("non-exhaustive match")
    }
}

func shift(term _goml_Term, amount int, cutoff int) _goml_Term {
    switch _goml_enum_tag_Term(term) {
    case 0:
        var t0 int = term._node._p0
        var t1 bool = t0 < cutoff
        var t2 int
        if t1 {
            t2 = t0
        } else {
            var t4 int = t0 + amount
            t2 = t4
        }
        var t3 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p0: t2,
                _tag: 0,
            },
        }
        return t3
    case 1:
        var t5 _goml_Term = term._node._p1
        var t6 int = cutoff + 1
        var t7 _goml_Term = shift(t5, amount, t6)
        var t8 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p1: t7,
                _tag: 1,
            },
        }
        return t8
    case 2:
        var t9 _goml_Term = term._node._p1
        var t10 _goml_Term = term._node._p2
        var t11 _goml_Term = shift(t9, amount, cutoff)
        var t12 _goml_Term = shift(t10, amount, cutoff)
        var t13 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p1: t11,
                _p2: t12,
                _tag: 2,
            },
        }
        return t13
    default:
        panic("non-exhaustive match")
    }
}

func instantiate(body _goml_Term, argument _goml_Term, depth int) _goml_Term {
    switch _goml_enum_tag_Term(body) {
    case 0:
        var t0 int = body._node._p0
        var t1 bool = t0 < depth
        if t1 {
            var t2 _goml_Term = _goml_Term{
                _node: &_goml_Term_node{
                    _p0: t0,
                    _tag: 0,
                },
            }
            return t2
        } else {
            var t3 bool = t0 == depth
            if t3 {
                var t4 _goml_Term = shift(argument, depth, 0)
                return t4
            } else {
                var t5 int = t0 - 1
                var t6 _goml_Term = _goml_Term{
                    _node: &_goml_Term_node{
                        _p0: t5,
                        _tag: 0,
                    },
                }
                return t6
            }
        }
    case 1:
        var t7 _goml_Term = body._node._p1
        var t8 int = depth + 1
        var t9 _goml_Term = instantiate(t7, argument, t8)
        var t10 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p1: t9,
                _tag: 1,
            },
        }
        return t10
    case 2:
        var t11 _goml_Term = body._node._p1
        var t12 _goml_Term = body._node._p2
        var t13 _goml_Term = instantiate(t11, argument, depth)
        var t14 _goml_Term = instantiate(t12, argument, depth)
        var t15 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p1: t13,
                _p2: t14,
                _tag: 2,
            },
        }
        return t15
    default:
        panic("non-exhaustive match")
    }
}

func substitute(term _goml_Term, sigma func(int) _goml_Term) _goml_Term {
    switch _goml_enum_tag_Term(term) {
    case 0:
        var t0 int = term._node._p0
        var t1 _goml_Term = sigma(t0)
        return t1
    case 1:
        var t2 _goml_Term = term._node._p1
        var t3 func(int) _goml_Term
        var t6 closure_env_lift_substitution_0 = closure_env_lift_substitution_0{
            sigma: sigma,
        }
        var t7 func(int) _goml_Term = func(p0 int) _goml_Term {
            return closure_lift_substitution_0_apply(t6, p0)
        }
        t3 = t7
        var t4 _goml_Term = substitute(t2, t3)
        var t5 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p1: t4,
                _tag: 1,
            },
        }
        return t5
    case 2:
        var t8 _goml_Term = term._node._p1
        var t9 _goml_Term = term._node._p2
        var t10 _goml_Term = substitute(t8, sigma)
        var t11 _goml_Term = substitute(t9, sigma)
        var t12 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p1: t10,
                _p2: t11,
                _tag: 2,
            },
        }
        return t12
    default:
        panic("non-exhaustive match")
    }
}

func check_translation(label string, term _goml_Named, context _goml_Context, expected _goml_Term) struct{} {
    var t0 _goml_Result__Term__string = translate(term, context)
    switch t0._tag {
    case 0:
        var t1 _goml_Term = t0._p0
        var t2 string = label + ": "
        var t3 string = render(t1)
        var t4 string = t2 + t3
        var t5 string = t4 + " equal="
        var t6 bool = _goml_PartialEq_Term_eq(t1, expected)
        var t7 string
        var t11 string = _goml_runtime_core_bool_to_string(t6)
        t7 = t11
        var t8 string = t5 + t7
        var t9 string = _goml_ToString_string_to_string(t8)
        _goml_runtime_core_string_println(t9)
        return struct{}{}
    case 1:
        var t12 string = t0._p1
        var t13 string = label + ": "
        var t14 string = t13 + t12
        var t15 string = _goml_ToString_string_to_string(t14)
        _goml_runtime_core_string_println(t15)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func check_beta(label string, body _goml_Term, argument _goml_Term, size int, expected _goml_Term) struct{} {
    var actual _goml_Term = instantiate(body, argument, 0)
    var t0 func(int) _goml_Term
    var t27 closure_env_beta_substitution_0 = closure_env_beta_substitution_0{
        argument: argument,
    }
    var t28 func(int) _goml_Term = func(p0 int) _goml_Term {
        return closure_beta_substitution_0_apply(t27, p0)
    }
    t0 = t28
    var simultaneous _goml_Term = substitute(body, t0)
    var t1 string = label + ": "
    var t2 string = render(actual)
    var t3 string = t1 + t2
    var t25 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t25)
    var t4 bool = _goml_PartialEq_Term_eq(actual, expected)
    var t5 string
    var t24 string = _goml_runtime_core_bool_to_string(t4)
    t5 = t24
    var t6 string = "expected=" + t5
    var t7 string = t6 + " simultaneous="
    var t8 bool = _goml_PartialEq_Term_eq(actual, simultaneous)
    var t9 string
    var t23 string = _goml_runtime_core_bool_to_string(t8)
    t9 = t23
    var t10 string = t7 + t9
    var t11 string = t10 + " scoped="
    var t12 int = size + 1
    var t13 bool = well_scoped(body, t12)
    var t14 bool
    if t13 {
        var t22 bool = well_scoped(argument, size)
        t14 = t22
    } else {
        t14 = false
    }
    var t15 bool
    if t14 {
        var t21 bool = well_scoped(actual, size)
        t15 = t21
    } else {
        t15 = false
    }
    var t16 string
    var t20 string = _goml_runtime_core_bool_to_string(t15)
    t16 = t20
    var t17 string = t11 + t16
    var t18 string = _goml_ToString_string_to_string(t17)
    _goml_runtime_core_string_println(t18)
    return struct{}{}
}

func main0() struct{} {
    var empty _goml_Context = _goml_Context{}
    var x _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _tag: 0,
        },
    }
    var y _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "y",
            _tag: 0,
        },
    }
    var z _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "z",
            _tag: 0,
        },
    }
    var zero _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p0: 0,
            _tag: 0,
        },
    }
    var one _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p0: 1,
            _tag: 0,
        },
    }
    var two _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p0: 2,
            _tag: 0,
        },
    }
    var identity _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: zero,
            _tag: 1,
        },
    }
    var t0 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: x,
            _tag: 1,
        },
    }
    check_translation("identity x", t0, empty, identity)
    var t1 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "y",
            _p1: y,
            _tag: 1,
        },
    }
    check_translation("identity y", t1, empty, identity)
    var t2 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "y",
            _p1: x,
            _tag: 1,
        },
    }
    var t3 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: t2,
            _tag: 1,
        },
    }
    var t4 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _tag: 1,
        },
    }
    var t5 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t4,
            _tag: 1,
        },
    }
    check_translation("outer", t3, empty, t5)
    var t6 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "y",
            _p1: y,
            _tag: 1,
        },
    }
    var t7 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: t6,
            _tag: 1,
        },
    }
    var t8 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: identity,
            _tag: 1,
        },
    }
    check_translation("inner", t7, empty, t8)
    var t9 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p1: x,
            _p2: y,
            _tag: 2,
        },
    }
    var t10 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "y",
            _p1: t9,
            _tag: 1,
        },
    }
    var t11 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: t10,
            _tag: 1,
        },
    }
    var t12 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _p2: zero,
            _tag: 2,
        },
    }
    var t13 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t12,
            _tag: 1,
        },
    }
    var t14 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t13,
            _tag: 1,
        },
    }
    check_translation("application", t11, empty, t14)
    var t15 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: x,
            _tag: 1,
        },
    }
    var t16 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p1: t15,
            _p2: x,
            _tag: 2,
        },
    }
    var t17 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: t16,
            _tag: 1,
        },
    }
    var t18 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: identity,
            _p2: zero,
            _tag: 2,
        },
    }
    var t19 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t18,
            _tag: 1,
        },
    }
    check_translation("shadowing", t17, empty, t19)
    var t20 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p1: x,
            _p2: y,
            _tag: 2,
        },
    }
    var t21 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "y",
            _p1: t20,
            _tag: 1,
        },
    }
    var t22 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p1: x,
            _p2: t21,
            _tag: 2,
        },
    }
    var t23 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: t22,
            _tag: 1,
        },
    }
    var t24 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _p2: zero,
            _tag: 2,
        },
    }
    var t25 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t24,
            _tag: 1,
        },
    }
    var t26 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: zero,
            _p2: t25,
            _tag: 2,
        },
    }
    var t27 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t26,
            _tag: 1,
        },
    }
    check_translation("relative address", t23, empty, t27)
    var t28 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p1: x,
            _p2: z,
            _tag: 2,
        },
    }
    var t29 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p1: y,
            _p2: z,
            _tag: 2,
        },
    }
    var t30 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p1: t28,
            _p2: t29,
            _tag: 2,
        },
    }
    var t31 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "z",
            _p1: t30,
            _tag: 1,
        },
    }
    var t32 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "y",
            _p1: t31,
            _tag: 1,
        },
    }
    var t33 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: t32,
            _tag: 1,
        },
    }
    var t34 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: two,
            _p2: zero,
            _tag: 2,
        },
    }
    var t35 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _p2: zero,
            _tag: 2,
        },
    }
    var t36 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t34,
            _p2: t35,
            _tag: 2,
        },
    }
    var t37 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t36,
            _tag: 1,
        },
    }
    var t38 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t37,
            _tag: 1,
        },
    }
    var t39 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t38,
            _tag: 1,
        },
    }
    check_translation("three binders", t33, empty, t39)
    var t40 _goml_Context = _goml_Context{
        _node: &_goml_Context_node{
            _p0: "z",
            _p1: empty,
            _tag: 1,
        },
    }
    var external _goml_Context = _goml_Context{
        _node: &_goml_Context_node{
            _p0: "y",
            _p1: t40,
            _tag: 1,
        },
    }
    check_translation("free y", y, external, zero)
    check_translation("free z", z, external, one)
    var t41 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: y,
            _tag: 1,
        },
    }
    var t42 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _tag: 1,
        },
    }
    check_translation("open y", t41, external, t42)
    var t43 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: z,
            _tag: 1,
        },
    }
    var t44 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: two,
            _tag: 1,
        },
    }
    check_translation("open z", t43, external, t44)
    var t45 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "y",
            _p1: y,
            _tag: 1,
        },
    }
    check_translation("external shadowing", t45, external, identity)
    var t46 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p0: "x",
            _p1: x,
            _tag: 1,
        },
    }
    var t47 _goml_Named = _goml_Named{
        _node: &_goml_Named_node{
            _p1: t46,
            _p2: x,
            _tag: 2,
        },
    }
    check_translation("missing", t47, empty, zero)
    var t48 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _tag: 1,
        },
    }
    var t49 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t48,
            _tag: 1,
        },
    }
    var t50 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: identity,
            _tag: 1,
        },
    }
    var t51 bool = _goml_PartialEq_Term_eq(t49, t50)
    var t52 bool = !t51
    var t53 string = _goml_ToString_bool_to_string(t52)
    var t54 string = "different binders=" + t53
    println__T_string(t54)
    var t55 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _p2: zero,
            _tag: 2,
        },
    }
    var open_function _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t55,
            _tag: 1,
        },
    }
    var shifted _goml_Term = shift(open_function, 1, 0)
    var t56 string = render(shifted)
    var t57 string = "shift cutoff: " + t56
    println__T_string(t57)
    var t58 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: two,
            _p2: zero,
            _tag: 2,
        },
    }
    var t59 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t58,
            _tag: 1,
        },
    }
    var t60 bool = _goml_PartialEq_Term_eq(shifted, t59)
    var t61 string = _goml_ToString_bool_to_string(t60)
    var t62 string = "shift expected=" + t61
    var t145 string = _goml_ToString_string_to_string(t62)
    _goml_runtime_core_string_println(t145)
    var t63 _goml_Term = shift(open_function, 0, 0)
    var t64 bool = _goml_PartialEq_Term_eq(t63, open_function)
    var t65 string
    var t144 string = _goml_runtime_core_bool_to_string(t64)
    t65 = t144
    var t66 string = "shift zero=" + t65
    var t142 string = _goml_ToString_string_to_string(t66)
    _goml_runtime_core_string_println(t142)
    var t67 _goml_Term = shift(identity, 3, 0)
    var t68 bool = _goml_PartialEq_Term_eq(t67, identity)
    var t69 string
    var t141 string = _goml_runtime_core_bool_to_string(t68)
    t69 = t141
    var t70 string = "shift closed=" + t69
    var t139 string = _goml_ToString_string_to_string(t70)
    _goml_runtime_core_string_println(t139)
    var t71 closure_env_main_0 = closure_env_main_0{}
    var t72 func(int) _goml_Term = func(p0 int) _goml_Term {
        return closure_main_0_apply(t71, p0)
    }
    var t73 _goml_Term = substitute(open_function, t72)
    var t74 bool = _goml_PartialEq_Term_eq(t73, open_function)
    var t75 string
    var t138 string = _goml_runtime_core_bool_to_string(t74)
    t75 = t138
    var t76 string = "substitution identity=" + t75
    var t136 string = _goml_ToString_string_to_string(t76)
    _goml_runtime_core_string_println(t136)
    var t77 closure_env_main_1 = closure_env_main_1{}
    var t78 func(int) _goml_Term = func(p0 int) _goml_Term {
        return closure_main_1_apply(t77, p0)
    }
    var t79 _goml_Term = substitute(open_function, t78)
    var t80 bool = _goml_PartialEq_Term_eq(t79, shifted)
    var t81 string
    var t135 string = _goml_runtime_core_bool_to_string(t80)
    t81 = t135
    var t82 string = "substitution shift=" + t81
    var t133 string = _goml_ToString_string_to_string(t82)
    _goml_runtime_core_string_println(t133)
    check_beta("identity beta", zero, identity, 0, identity)
    var t83 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _tag: 1,
        },
    }
    var t84 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _tag: 1,
        },
    }
    check_beta("avoid capture", t83, zero, 1, t84)
    var t85 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: two,
            _p2: one,
            _tag: 2,
        },
    }
    var t86 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t85,
            _p2: zero,
            _tag: 2,
        },
    }
    var t87 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t86,
            _tag: 1,
        },
    }
    var t88 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _p2: one,
            _tag: 2,
        },
    }
    var t89 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t88,
            _p2: zero,
            _tag: 2,
        },
    }
    var t90 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t89,
            _tag: 1,
        },
    }
    check_beta("all three cases", t87, zero, 1, t90)
    var t91 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: one,
            _tag: 1,
        },
    }
    var t92 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: shifted,
            _tag: 1,
        },
    }
    check_beta("argument local binder", t91, open_function, 1, t92)
    var t93 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: two,
            _p2: zero,
            _tag: 2,
        },
    }
    var t94 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t93,
            _tag: 1,
        },
    }
    var t95 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t94,
            _tag: 1,
        },
    }
    var t96 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: two,
            _p2: zero,
            _tag: 2,
        },
    }
    var t97 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t96,
            _tag: 1,
        },
    }
    var t98 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: t97,
            _tag: 1,
        },
    }
    check_beta("two nested binders", t95, zero, 1, t98)
    var t99 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: zero,
            _tag: 1,
        },
    }
    check_beta("unused argument", t99, open_function, 1, identity)
    check_beta("remove external slot", one, identity, 1, zero)
    var t100 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: zero,
            _p2: zero,
            _tag: 2,
        },
    }
    var t101 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p1: identity,
            _p2: identity,
            _tag: 2,
        },
    }
    check_beta("duplicate argument", t100, identity, 0, t101)
    var t102 bool = well_scoped(identity, 0)
    var t103 string
    var t132 string = _goml_runtime_core_bool_to_string(t102)
    t103 = t132
    var t104 string = "closed scope=" + t103
    var t130 string = _goml_ToString_string_to_string(t104)
    _goml_runtime_core_string_println(t130)
    var t105 bool = well_scoped(open_function, 1)
    var t106 string
    var t129 string = _goml_runtime_core_bool_to_string(t105)
    t106 = t129
    var t107 string = "open scope=" + t106
    var t127 string = _goml_ToString_string_to_string(t107)
    _goml_runtime_core_string_println(t127)
    var t108 bool = well_scoped(open_function, 0)
    var t109 string
    var t126 string = _goml_runtime_core_bool_to_string(t108)
    t109 = t126
    var t110 string = "missing external scope=" + t109
    var t124 string = _goml_ToString_string_to_string(t110)
    _goml_runtime_core_string_println(t124)
    var t111 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p0: -1,
            _tag: 0,
        },
    }
    var t112 bool = well_scoped(t111, 1)
    var t113 string
    var t123 string = _goml_runtime_core_bool_to_string(t112)
    t113 = t123
    var t114 string = "negative index=" + t113
    var t121 string = _goml_ToString_string_to_string(t114)
    _goml_runtime_core_string_println(t121)
    var t115 bool = well_scoped(one, 1)
    var t116 string
    var t120 string = _goml_runtime_core_bool_to_string(t115)
    t116 = t120
    var t117 string = "index at boundary=" + t116
    var t118 string = _goml_ToString_string_to_string(t117)
    _goml_runtime_core_string_println(t118)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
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

func closure_lift_substitution_0_apply(env closure_env_lift_substitution_0, index int) _goml_Term {
    var sigma func(int) _goml_Term = env.sigma
    var t0 bool = index == 0
    if t0 {
        var t1 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p0: 0,
                _tag: 0,
            },
        }
        return t1
    } else {
        var t2 int = index - 1
        var t3 _goml_Term = sigma(t2)
        var t4 _goml_Term = shift(t3, 1, 0)
        return t4
    }
}

func closure_beta_substitution_0_apply(env closure_env_beta_substitution_0, index int) _goml_Term {
    var argument _goml_Term = env.argument
    var t0 bool = index == 0
    if t0 {
        return argument
    } else {
        var t1 int = index - 1
        var t2 _goml_Term = _goml_Term{
            _node: &_goml_Term_node{
                _p0: t1,
                _tag: 0,
            },
        }
        return t2
    }
}

func closure_main_0_apply(env closure_env_main_0, index int) _goml_Term {
    var t0 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p0: index,
            _tag: 0,
        },
    }
    return t0
}

func closure_main_1_apply(env closure_env_main_1, index int) _goml_Term {
    var t0 int = index + 1
    var t1 _goml_Term = _goml_Term{
        _node: &_goml_Term_node{
            _p0: t0,
            _tag: 0,
        },
    }
    return t1
}

func main() {
    main0()
}
