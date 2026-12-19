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

func _goml_runtime_core_string_get(s string, i int) rune {
    return rune(s[i])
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

func _goml_runtime_core_char_to_string(x rune) string {
    return string(x)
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

type _goml_vec_Token struct {
    items []_goml_Token
}

func vec_new__Token() *_goml_vec_Token {
    return &_goml_vec_Token{
        items: nil,
    }
}

func vec_with_capacity__Token(capacity int) *_goml_vec_Token {
    return &_goml_vec_Token{
        items: make([]_goml_Token, 0, capacity),
    }
}

func vec_push__Token(vec *_goml_vec_Token, elem _goml_Token) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Token(vec *_goml_vec_Token, index int) _goml_Token {
    return vec.items[index]
}

func vec_len__Token(vec *_goml_vec_Token) int {
    return int(len(vec.items))
}

type _goml_vec_Binding struct {
    items []_goml_Binding
}

func vec_new__Binding() *_goml_vec_Binding {
    return &_goml_vec_Binding{
        items: nil,
    }
}

func vec_with_capacity__Binding(capacity int) *_goml_vec_Binding {
    return &_goml_vec_Binding{
        items: make([]_goml_Binding, 0, capacity),
    }
}

func vec_push__Binding(vec *_goml_vec_Binding, elem _goml_Binding) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Binding(vec *_goml_vec_Binding, index int) _goml_Binding {
    return vec.items[index]
}

func vec_len__Binding(vec *_goml_vec_Binding) int {
    return int(len(vec.items))
}

type _goml_vec_SExpr struct {
    items []_goml_SExpr
}

func vec_new__SExpr() *_goml_vec_SExpr {
    return &_goml_vec_SExpr{
        items: nil,
    }
}

func vec_with_capacity__SExpr(capacity int) *_goml_vec_SExpr {
    return &_goml_vec_SExpr{
        items: make([]_goml_SExpr, 0, capacity),
    }
}

func vec_push__SExpr(vec *_goml_vec_SExpr, elem _goml_SExpr) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__SExpr(vec *_goml_vec_SExpr, index int) _goml_SExpr {
    return vec.items[index]
}

func vec_len__SExpr(vec *_goml_vec_SExpr) int {
    return int(len(vec.items))
}

type _goml_vec_Value struct {
    items []_goml_Value
}

func vec_new__Value() *_goml_vec_Value {
    return &_goml_vec_Value{
        items: nil,
    }
}

func vec_with_capacity__Value(capacity int) *_goml_vec_Value {
    return &_goml_vec_Value{
        items: make([]_goml_Value, 0, capacity),
    }
}

func vec_push__Value(vec *_goml_vec_Value, elem _goml_Value) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Value(vec *_goml_vec_Value, index int) _goml_Value {
    return vec.items[index]
}

func vec_len__Value(vec *_goml_vec_Value) int {
    return int(len(vec.items))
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

func vec_len__string(vec *_goml_vec_string) int {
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

type _goml_ref_string struct {
    value string
}

func ref__string(value string) *_goml_ref_string {
    return &_goml_ref_string{
        value: value,
    }
}

func ref_get__string(reference *_goml_ref_string) string {
    return reference.value
}

func ref_set__string(reference *_goml_ref_string, value string) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_Vec_Token struct {
    value *_goml_vec_Token
}

func ref__Vec_Token(value *_goml_vec_Token) *_goml_ref_Vec_Token {
    return &_goml_ref_Vec_Token{
        value: value,
    }
}

func ref_get__Vec_Token(reference *_goml_ref_Vec_Token) *_goml_vec_Token {
    return reference.value
}

func ref_set__Vec_Token(reference *_goml_ref_Vec_Token, value *_goml_vec_Token) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_Value struct {
    value _goml_Value
}

func ref__Value(value _goml_Value) *_goml_ref_Value {
    return &_goml_ref_Value{
        value: value,
    }
}

func ref_get__Value(reference *_goml_ref_Value) _goml_Value {
    return reference.value
}

func ref_set__Value(reference *_goml_ref_Value, value _goml_Value) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_Vec_SExpr struct {
    value *_goml_vec_SExpr
}

func ref__Vec_SExpr(value *_goml_vec_SExpr) *_goml_ref_Vec_SExpr {
    return &_goml_ref_Vec_SExpr{
        value: value,
    }
}

func ref_get__Vec_SExpr(reference *_goml_ref_Vec_SExpr) *_goml_vec_SExpr {
    return reference.value
}

func ref_set__Vec_SExpr(reference *_goml_ref_Vec_SExpr, value *_goml_vec_SExpr) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_Vec_Binding struct {
    value *_goml_vec_Binding
}

func ref__Vec_Binding(value *_goml_vec_Binding) *_goml_ref_Vec_Binding {
    return &_goml_ref_Vec_Binding{
        value: value,
    }
}

func ref_get__Vec_Binding(reference *_goml_ref_Vec_Binding) *_goml_vec_Binding {
    return reference.value
}

func ref_set__Vec_Binding(reference *_goml_ref_Vec_Binding, value *_goml_vec_Binding) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_Vec_string struct {
    value *_goml_vec_string
}

func ref__Vec_string(value *_goml_vec_string) *_goml_ref_Vec_string {
    return &_goml_ref_Vec_string{
        value: value,
    }
}

func ref_get__Vec_string(reference *_goml_ref_Vec_string) *_goml_vec_string {
    return reference.value
}

func ref_set__Vec_string(reference *_goml_ref_Vec_string, value *_goml_vec_string) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_Vec_Value struct {
    value *_goml_vec_Value
}

func ref__Vec_Value(value *_goml_vec_Value) *_goml_ref_Vec_Value {
    return &_goml_ref_Vec_Value{
        value: value,
    }
}

func ref_get__Vec_Value(reference *_goml_ref_Vec_Value) *_goml_vec_Value {
    return reference.value
}

func ref_set__Vec_Value(reference *_goml_ref_Vec_Value, value *_goml_vec_Value) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_Tuple2_Token_int struct {
    _0 _goml_Token
    _1 int
}

type _goml_Tuple2_9Vec_SExpr_int struct {
    _0 *_goml_vec_SExpr
    _1 int
}

type _goml_Tuple2_SExpr_int struct {
    _0 _goml_SExpr
    _1 int
}

type _goml_Tuple3_bool_char_int struct {
    _0 bool
    _1 rune
    _2 int
}

type _goml_Tuple2_bool_char struct {
    _0 bool
    _1 rune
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

type _goml_Binding struct {
    name string
    value _goml_Value
}

type _goml_Lambda struct {
    params *_goml_vec_string
    body _goml_SExpr
    env *_goml_vec_Binding
    global *_goml_ref_Vec_Binding
}

type _goml_Ordering uint8

type _goml_Token struct {
    _p0 string
    _p1 int32
    _p2 bool
    _tag uint8
}

type _goml_Value interface {
    isValue()
}

type _goml_Value_Int struct {
    _0 int32
}

func (_ _goml_Value_Int) isValue() {}

type _goml_Value_Bool struct {
    _0 bool
}

func (_ _goml_Value_Bool) isValue() {}

type _goml_Func struct {
    _0 _goml_Lambda
}

func (_ _goml_Func) isValue() {}

type _goml_Nil struct {}

func (_ _goml_Nil) isValue() {}

type _goml_SExpr interface {
    isSExpr()
}

type _goml_SExpr_Int struct {
    _0 int32
}

func (_ _goml_SExpr_Int) isSExpr() {}

type _goml_SExpr_Bool struct {
    _0 bool
}

func (_ _goml_SExpr_Bool) isSExpr() {}

type _goml_SExpr_Sym struct {
    _0 string
}

func (_ _goml_SExpr_Sym) isSExpr() {}

type _goml_List struct {
    _0 *_goml_vec_SExpr
}

func (_ _goml_List) isSExpr() {}

type _goml_Option__char uint64

func is_int_text(text string) bool {
    var len_ int
    var t40 int = _goml_runtime_core_string_len(text)
    len_ = t40
    var t0 bool = len_ == 0
    if t0 {
        return false
    } else {
        var i *_goml_ref_int
        var value_7 int = 0
        var t39 *_goml_ref_int = ref__int(value_7)
        i = t39
        var saw_digit *_goml_ref_bool
        var value_6 bool = false
        var t38 *_goml_ref_bool = ref__bool(value_6)
        saw_digit = t38
        var ok *_goml_ref_bool
        var value_5 bool = true
        var t37 *_goml_ref_bool = ref__bool(value_5)
        ok = t37
        var started *_goml_ref_bool
        var value_4 bool = false
        var t36 *_goml_ref_bool = ref__bool(value_4)
        started = t36
        Loop_loop0:
        for {
            var t4 bool
            var t35 bool = ref_get__bool(ok)
            t4 = t35
            var t5 bool
            if t4 {
                var t32 int
                var t34 int = ref_get__int(i)
                t32 = t34
                var t33 bool = t32 < len_
                t5 = t33
            } else {
                t5 = false
            }
            if t5 {
                var t6 int
                var t31 int = ref_get__int(i)
                t6 = t31
                var ch rune
                var t30 rune = string_get_1(text, t6)
                ch = t30
                var t7 bool
                var t29 bool = ref_get__bool(started)
                t7 = t29
                var t8 bool = !t7
                var t9 bool
                if t8 {
                    var t28 bool = ch == 45
                    t9 = t28
                } else {
                    t9 = false
                }
                if t9 {
                    var value bool = true
                    ref_set__bool(started, value)
                    var t11 int
                    var t14 int = ref_get__int(i)
                    t11 = t14
                    var t12 int = t11 + 1
                    ref_set__int(i, t12)
                    continue
                } else {
                    var t16 bool
                    var t26 bool = ch >= 48
                    if t26 {
                        var t27 bool = ch <= 57
                        t16 = t27
                    } else {
                        t16 = false
                    }
                    if t16 {
                        var value_2 bool = true
                        ref_set__bool(started, value_2)
                        var value_1 bool = true
                        ref_set__bool(saw_digit, value_1)
                        var t19 int
                        var t22 int = ref_get__int(i)
                        t19 = t22
                        var t20 int = t19 + 1
                        ref_set__int(i, t20)
                        continue
                    } else {
                        var value_3 bool = false
                        ref_set__bool(ok, value_3)
                        continue
                    }
                }
            } else {
                break Loop_loop0
            }
        }
        var t1 bool
        var t3 bool = ref_get__bool(ok)
        t1 = t3
        if t1 {
            var t2 bool = ref_get__bool(saw_digit)
            return t2
        } else {
            return false
        }
    }
}

func parse_int32(text string) int32 {
    var len_ int = string_len(text)
    var i *_goml_ref_int = _goml_Ref_isize_new(0)
    var negative *_goml_ref_bool = _goml_Ref_bool_new(false)
    var started *_goml_ref_bool
    var value_4 bool = false
    var t38 *_goml_ref_bool = ref__bool(value_4)
    started = t38
    var acc *_goml_ref_int32
    var value_3 int32 = 0
    var t37 *_goml_ref_int32 = ref__int32(value_3)
    acc = t37
    Loop_loop0:
    for {
        var t6 int
        var t36 int = ref_get__int(i)
        t6 = t36
        var t7 bool = t6 < len_
        if t7 {
            var t8 int
            var t35 int = ref_get__int(i)
            t8 = t35
            var ch rune
            var t34 rune = string_get_1(text, t8)
            ch = t34
            var t9 bool
            var t33 bool = ref_get__bool(started)
            t9 = t33
            var t10 bool = !t9
            var t11 bool
            if t10 {
                var t32 bool = ch == 45
                t11 = t32
            } else {
                t11 = false
            }
            if t11 {
                var value_1 bool = true
                ref_set__bool(started, value_1)
                var value bool = true
                ref_set__bool(negative, value)
                var t14 int
                var t17 int = ref_get__int(i)
                t14 = t17
                var t15 int = t14 + 1
                ref_set__int(i, t15)
                continue
            } else {
                var value_2 bool = true
                ref_set__bool(started, value_2)
                var d int32
                switch ch {
                case 48:
                    d = 0
                case 49:
                    d = 1
                case 50:
                    d = 2
                case 51:
                    d = 3
                case 52:
                    d = 4
                case 53:
                    d = 5
                case 54:
                    d = 6
                case 55:
                    d = 7
                case 56:
                    d = 8
                case 57:
                    d = 9
                default:
                    d = 0
                }
                var t21 int32
                var t30 int32 = ref_get__int32(acc)
                t21 = t30
                var t22 int32 = t21 * 10
                var t23 int32 = t22 + d
                ref_set__int32(acc, t23)
                var t25 int
                var t28 int = ref_get__int(i)
                t25 = t28
                var t26 int = t25 + 1
                ref_set__int(i, t26)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    var t0 bool
    var t5 bool = ref_get__bool(negative)
    t0 = t5
    if t0 {
        var t1 int32
        var t3 int32 = ref_get__int32(acc)
        t1 = t3
        var t2 int32 = 0 - t1
        return t2
    } else {
        var t4 int32 = ref_get__int32(acc)
        return t4
    }
}

func lex_atom(source string, start int) _goml_Tuple2_Token_int {
    var len_ int
    var t41 int = _goml_runtime_core_string_len(source)
    len_ = t41
    var text *_goml_ref_string
    var value_2 string = ""
    var t40 *_goml_ref_string = ref__string(value_2)
    text = t40
    var i *_goml_ref_int
    var t39 *_goml_ref_int = ref__int(start)
    i = t39
    var done *_goml_ref_bool
    var value_1 bool = false
    var t38 *_goml_ref_bool = ref__bool(value_1)
    done = t38
    Loop_loop0:
    for {
        var t11 bool
        var t37 bool = ref_get__bool(done)
        t11 = t37
        var t12 bool = !t11
        var t13 bool
        if t12 {
            var t34 int
            var t36 int = ref_get__int(i)
            t34 = t36
            var t35 bool = t34 < len_
            t13 = t35
        } else {
            t13 = false
        }
        if t13 {
            var t14 int
            var t33 int = ref_get__int(i)
            t14 = t33
            var ch rune
            var t32 rune = string_get_1(source, t14)
            ch = t32
            var t15 bool
            var t28 bool = ch == 40
            var t29 bool
            if t28 {
                t29 = true
            } else {
                var t31 bool = ch == 41
                t29 = t31
            }
            if t29 {
                t15 = true
                if t15 {
                    var value bool = true
                    ref_set__bool(done, value)
                    continue
                } else {
                    var t17 string
                    var t27 string = ref_get__string(text)
                    t17 = t27
                    var t18 string
                    var t26 string = char_to_string_1(ch)
                    t18 = t26
                    var t19 string = t17 + t18
                    ref_set__string(text, t19)
                    var t21 int
                    var t24 int = ref_get__int(i)
                    t21 = t24
                    var t22 int = t21 + 1
                    ref_set__int(i, t22)
                    continue
                }
            } else {
                var t30 bool = ch == 32
                t15 = t30
                if t15 {
                    var value bool = true
                    ref_set__bool(done, value)
                    continue
                } else {
                    var t17 string
                    var t27 string = ref_get__string(text)
                    t17 = t27
                    var t18 string
                    var t26 string = char_to_string_1(ch)
                    t18 = t26
                    var t19 string = t17 + t18
                    ref_set__string(text, t19)
                    var t21 int
                    var t24 int = ref_get__int(i)
                    t21 = t24
                    var t22 int = t21 + 1
                    ref_set__int(i, t22)
                    continue
                }
            }
        } else {
            break Loop_loop0
        }
    }
    var atom string
    var t10 string = ref_get__string(text)
    atom = t10
    var t0 _goml_Token
    switch atom {
    case "true":
        var t4 _goml_Token = _goml_Token{
            _p2: true,
            _tag: 4,
        }
        t0 = t4
    case "false":
        var t5 _goml_Token = _goml_Token{
            _p2: false,
            _tag: 4,
        }
        t0 = t5
    default:
        var t6 bool = is_int_text(atom)
        if t6 {
            var t7 int32 = parse_int32(atom)
            var t8 _goml_Token = _goml_Token{
                _p1: t7,
                _tag: 3,
            }
            t0 = t8
        } else {
            var t9 _goml_Token = _goml_Token{
                _p0: atom,
                _tag: 2,
            }
            t0 = t9
        }
    }
    var t1 int
    var t3 int = ref_get__int(i)
    t1 = t3
    var t2 _goml_Tuple2_Token_int = _goml_Tuple2_Token_int{
        _0: t0,
        _1: t1,
    }
    return t2
}

func lex(source string) *_goml_vec_Token {
    var len_ int
    var t46 int = _goml_runtime_core_string_len(source)
    len_ = t46
    var toks0 *_goml_vec_Token
    var t45 *_goml_vec_Token = vec_new__Token()
    toks0 = t45
    var toks *_goml_ref_Vec_Token
    var t44 *_goml_ref_Vec_Token = ref__Vec_Token(toks0)
    toks = t44
    var i *_goml_ref_int
    var value int = 0
    var t43 *_goml_ref_int = ref__int(value)
    i = t43
    Loop_loop0:
    for {
        var t1 int
        var t42 int = ref_get__int(i)
        t1 = t42
        var t2 bool = t1 < len_
        if t2 {
            var t3 int
            var t41 int = ref_get__int(i)
            t3 = t41
            var ch rune
            var t40 rune = string_get_1(source, t3)
            ch = t40
            var t4 bool = ch == 40
            if t4 {
                var t5 *_goml_vec_Token
                var t13 *_goml_vec_Token = ref_get__Vec_Token(toks)
                t5 = t13
                var t6 *_goml_vec_Token = _goml_Vec_Token_pushed(t5, _goml_Token{
                    _tag: 0,
                })
                ref_set__Vec_Token(toks, t6)
                var t8 int
                var t11 int = ref_get__int(i)
                t8 = t11
                var t9 int = t8 + 1
                ref_set__int(i, t9)
                continue
            } else {
                var t14 bool = ch == 41
                if t14 {
                    var t15 *_goml_vec_Token
                    var t23 *_goml_vec_Token = ref_get__Vec_Token(toks)
                    t15 = t23
                    var t16 *_goml_vec_Token = _goml_Vec_Token_pushed(t15, _goml_Token{
                        _tag: 1,
                    })
                    ref_set__Vec_Token(toks, t16)
                    var t18 int
                    var t21 int = ref_get__int(i)
                    t18 = t21
                    var t19 int = t18 + 1
                    ref_set__int(i, t19)
                    continue
                } else {
                    var t24 bool = ch == 32
                    if t24 {
                        var t25 int
                        var t28 int = ref_get__int(i)
                        t25 = t28
                        var t26 int = t25 + 1
                        ref_set__int(i, t26)
                        continue
                    } else {
                        var t29 int
                        var t39 int = ref_get__int(i)
                        t29 = t39
                        var t30 _goml_Tuple2_Token_int = lex_atom(source, t29)
                        var t31 _goml_Token = t30._0
                        var t32 int = t30._1
                        var t33 *_goml_vec_Token
                        var t38 *_goml_vec_Token = ref_get__Vec_Token(toks)
                        t33 = t38
                        var t34 *_goml_vec_Token = _goml_Vec_Token_pushed(t33, t31)
                        ref_set__Vec_Token(toks, t34)
                        ref_set__int(i, t32)
                        continue
                    }
                }
            }
        } else {
            break Loop_loop0
        }
    }
    var t0 *_goml_vec_Token = ref_get__Vec_Token(toks)
    return t0
}

func env_lookup(env *_goml_vec_Binding, name string) _goml_Value {
    var t0 int
    var t25 int = vec_len__Binding(env)
    t0 = t25
    var t1 int = t0 - 1
    var i *_goml_ref_int
    var t24 *_goml_ref_int = ref__int(t1)
    i = t24
    var result *_goml_ref_Value
    var t23 *_goml_ref_Value = ref__Value(_goml_Nil{})
    result = t23
    var done *_goml_ref_bool
    var value_1 bool = false
    var t22 *_goml_ref_bool = ref__bool(value_1)
    done = t22
    Loop_loop0:
    for {
        var t3 bool
        var t21 bool = ref_get__bool(done)
        t3 = t21
        var t4 bool = !t3
        var t5 bool
        if t4 {
            var t18 int
            var t20 int = ref_get__int(i)
            t18 = t20
            var t19 bool = t18 >= 0
            t5 = t19
        } else {
            t5 = false
        }
        if t5 {
            var t6 int
            var t17 int = ref_get__int(i)
            t6 = t17
            var binding _goml_Binding = vec_get__Binding(env, t6)
            var t7 string = binding.name
            var t8 bool = t7 == name
            if t8 {
                var t9 _goml_Value = binding.value
                ref_set__Value(result, t9)
                var value bool = true
                ref_set__bool(done, value)
                continue
            } else {
                var t13 int
                var t16 int = ref_get__int(i)
                t13 = t16
                var t14 int = t13 - 1
                ref_set__int(i, t14)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    var t2 _goml_Value = ref_get__Value(result)
    return t2
}

func parse_list(tokens *_goml_vec_Token, start int) _goml_Tuple2_9Vec_SExpr_int {
    var acc *_goml_vec_SExpr
    var t37 *_goml_vec_SExpr = vec_new__SExpr()
    acc = t37
    var exprs *_goml_ref_Vec_SExpr
    var t36 *_goml_ref_Vec_SExpr = ref__Vec_SExpr(acc)
    exprs = t36
    var i *_goml_ref_int
    var t35 *_goml_ref_int = ref__int(start)
    i = t35
    var done *_goml_ref_bool
    var value_1 bool = false
    var t34 *_goml_ref_bool = ref__bool(value_1)
    done = t34
    Loop_loop0:
    for {
        var t5 bool
        var t33 bool = ref_get__bool(done)
        t5 = t33
        var t6 bool = !t5
        var t7 bool
        if t6 {
            var t28 int
            var t32 int = ref_get__int(i)
            t28 = t32
            var t29 int
            var t31 int = vec_len__Token(tokens)
            t29 = t31
            var t30 bool = t28 < t29
            t7 = t30
        } else {
            t7 = false
        }
        if t7 {
            var t8 int
            var t27 int = ref_get__int(i)
            t8 = t27
            var t9 _goml_Token = vec_get__Token(tokens, t8)
            switch t9._tag {
            case 1:
                var value bool = true
                ref_set__bool(done, value)
                var t11 int
                var t14 int = ref_get__int(i)
                t11 = t14
                var t12 int = t11 + 1
                ref_set__int(i, t12)
                continue
            default:
                var t16 int
                var t26 int = ref_get__int(i)
                t16 = t26
                var t17 _goml_Tuple2_SExpr_int = parse_expr(tokens, t16)
                var t18 _goml_SExpr = t17._0
                var t19 int = t17._1
                var t20 *_goml_vec_SExpr
                var t25 *_goml_vec_SExpr = ref_get__Vec_SExpr(exprs)
                t20 = t25
                var t21 *_goml_vec_SExpr = _goml_Vec_SExpr_pushed(t20, t18)
                ref_set__Vec_SExpr(exprs, t21)
                ref_set__int(i, t19)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    var t0 *_goml_vec_SExpr
    var t4 *_goml_vec_SExpr = ref_get__Vec_SExpr(exprs)
    t0 = t4
    var t1 int
    var t3 int = ref_get__int(i)
    t1 = t3
    var t2 _goml_Tuple2_9Vec_SExpr_int = _goml_Tuple2_9Vec_SExpr_int{
        _0: t0,
        _1: t1,
    }
    return t2
}

func parse_expr(tokens *_goml_vec_Token, start int) _goml_Tuple2_SExpr_int {
    var t0 _goml_Token = vec_get__Token(tokens, start)
    switch t0._tag {
    case 0:
        var t1 int = start + 1
        var t2 _goml_Tuple2_9Vec_SExpr_int = parse_list(tokens, t1)
        var t3 *_goml_vec_SExpr = t2._0
        var t4 int = t2._1
        var t5 _goml_SExpr = _goml_List{
            _0: t3,
        }
        var t6 _goml_Tuple2_SExpr_int = _goml_Tuple2_SExpr_int{
            _0: t5,
            _1: t4,
        }
        return t6
    case 1:
        var t7 _goml_SExpr = _goml_SExpr_Sym{
            _0: ")",
        }
        var t8 int = start + 1
        var t9 _goml_Tuple2_SExpr_int = _goml_Tuple2_SExpr_int{
            _0: t7,
            _1: t8,
        }
        return t9
    case 2:
        var t10 string = t0._p0
        var t11 _goml_SExpr = _goml_SExpr_Sym{
            _0: t10,
        }
        var t12 int = start + 1
        var t13 _goml_Tuple2_SExpr_int = _goml_Tuple2_SExpr_int{
            _0: t11,
            _1: t12,
        }
        return t13
    case 3:
        var t14 int32 = t0._p1
        var t15 _goml_SExpr = _goml_SExpr_Int{
            _0: t14,
        }
        var t16 int = start + 1
        var t17 _goml_Tuple2_SExpr_int = _goml_Tuple2_SExpr_int{
            _0: t15,
            _1: t16,
        }
        return t17
    case 4:
        var t18 bool = t0._p2
        var t19 _goml_SExpr = _goml_SExpr_Bool{
            _0: t18,
        }
        var t20 int = start + 1
        var t21 _goml_Tuple2_SExpr_int = _goml_Tuple2_SExpr_int{
            _0: t19,
            _1: t20,
        }
        return t21
    default:
        panic("non-exhaustive match")
    }
}

func parse_program(tokens *_goml_vec_Token) *_goml_vec_SExpr {
    var i *_goml_ref_int
    var value int = 0
    var t19 *_goml_ref_int = ref__int(value)
    i = t19
    var acc *_goml_vec_SExpr
    var t18 *_goml_vec_SExpr = vec_new__SExpr()
    acc = t18
    var exprs *_goml_ref_Vec_SExpr
    var t17 *_goml_ref_Vec_SExpr = ref__Vec_SExpr(acc)
    exprs = t17
    Loop_loop0:
    for {
        var t1 int
        var t16 int = ref_get__int(i)
        t1 = t16
        var t2 int
        var t15 int = vec_len__Token(tokens)
        t2 = t15
        var t3 bool = t1 < t2
        if t3 {
            var t4 int
            var t14 int = ref_get__int(i)
            t4 = t14
            var t5 _goml_Tuple2_SExpr_int = parse_expr(tokens, t4)
            var t6 _goml_SExpr = t5._0
            var t7 int = t5._1
            var t8 *_goml_vec_SExpr
            var t13 *_goml_vec_SExpr = ref_get__Vec_SExpr(exprs)
            t8 = t13
            var t9 *_goml_vec_SExpr = _goml_Vec_SExpr_pushed(t8, t6)
            ref_set__Vec_SExpr(exprs, t9)
            ref_set__int(i, t7)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 *_goml_vec_SExpr = ref_get__Vec_SExpr(exprs)
    return t0
}

func eval(expr _goml_SExpr, local *_goml_vec_Binding, global *_goml_ref_Vec_Binding) _goml_Value {
    switch expr.(type) {
    case _goml_SExpr_Int:
        var t0 int32 = expr.(_goml_SExpr_Int)._0
        var t1 _goml_Value = _goml_Value_Int{
            _0: t0,
        }
        return t1
    case _goml_SExpr_Bool:
        var t2 bool = expr.(_goml_SExpr_Bool)._0
        var t3 _goml_Value = _goml_Value_Bool{
            _0: t2,
        }
        return t3
    case _goml_SExpr_Sym:
        var t4 string = expr.(_goml_SExpr_Sym)._0
        var t5 *_goml_vec_Binding
        var t8 *_goml_vec_Binding = ref_get__Vec_Binding(global)
        t5 = t8
        var t6 _goml_Value = env_lookup(local, t4)
        switch t6.(type) {
        case _goml_Nil:
            var t7 _goml_Value = env_lookup(t5, t4)
            return t7
        default:
            return t6
        }
    case _goml_List:
        var t9 *_goml_vec_SExpr = expr.(_goml_List)._0
        var t10 int = _goml_Vec_SExpr_len(t9)
        var t11 bool = t10 == 0
        if t11 {
            return _goml_Nil{}
        } else {
            var head _goml_SExpr = vec_get__SExpr(t9, 0)
            switch head.(type) {
            case _goml_SExpr_Sym:
                var t12 string = head.(_goml_SExpr_Sym)._0
                var t13 _goml_Value = eval_list_sym(t12, t9, local, global)
                return t13
            default:
                var f _goml_Value = eval(head, local, global)
                var args *_goml_vec_Value = eval_args(t9, 1, local, global)
                var t14 _goml_Value = apply(f, args, global)
                return t14
            }
        }
    default:
        panic("non-exhaustive match")
    }
}

func eval_list_sym(name string, items *_goml_vec_SExpr, local *_goml_vec_Binding, global *_goml_ref_Vec_Binding) _goml_Value {
    switch name {
    case "begin":
        var t0 _goml_Value = eval_begin(items, 1, local, global)
        return t0
    case "define":
        var t1 int
        var t9 int = vec_len__SExpr(items)
        t1 = t9
        var t2 bool = t1 == 3
        if t2 {
            var t3 _goml_SExpr = vec_get__SExpr(items, 1)
            switch t3.(type) {
            case _goml_SExpr_Sym:
                var t4 string = t3.(_goml_SExpr_Sym)._0
                var t5 _goml_SExpr = vec_get__SExpr(items, 2)
                var value _goml_Value = eval(t5, local, global)
                var env *_goml_vec_Binding
                var t8 *_goml_vec_Binding = ref_get__Vec_Binding(global)
                env = t8
                var t6 _goml_Binding = _goml_Binding{
                    name: t4,
                    value: value,
                }
                var updated *_goml_vec_Binding = _goml_Vec_Binding_pushed(env, t6)
                ref_set__Vec_Binding(global, updated)
                return value
            default:
                return _goml_Nil{}
            }
        } else {
            return _goml_Nil{}
        }
    case "if":
        var t10 int
        var t21 int = vec_len__SExpr(items)
        t10 = t21
        var t11 bool = t10 == 4
        if t11 {
            var t12 _goml_SExpr = vec_get__SExpr(items, 1)
            var cond _goml_Value = eval(t12, local, global)
            var t13 bool
            switch cond.(type) {
            case _goml_Value_Int:
                var t18 int32 = cond.(_goml_Value_Int)._0
                var t19 bool = t18 != 0
                t13 = t19
            case _goml_Value_Bool:
                var t20 bool = cond.(_goml_Value_Bool)._0
                t13 = t20
            case _goml_Func:
                t13 = true
            case _goml_Nil:
                t13 = false
            default:
                panic("non-exhaustive match")
            }
            if t13 {
                var t14 _goml_SExpr = vec_get__SExpr(items, 2)
                var t15 _goml_Value = eval(t14, local, global)
                return t15
            } else {
                var t16 _goml_SExpr = vec_get__SExpr(items, 3)
                var t17 _goml_Value = eval(t16, local, global)
                return t17
            }
        } else {
            return _goml_Nil{}
        }
    case "lambda":
        var t22 int
        var t28 int = vec_len__SExpr(items)
        t22 = t28
        var t23 bool = t22 == 3
        if t23 {
            var t24 _goml_SExpr = vec_get__SExpr(items, 1)
            switch t24.(type) {
            case _goml_List:
                var t25 *_goml_vec_SExpr = t24.(_goml_List)._0
                var params *_goml_vec_string = params_from_sexprs(t25)
                var body _goml_SExpr = vec_get__SExpr(items, 2)
                var t26 _goml_Lambda = _goml_Lambda{
                    params: params,
                    body: body,
                    env: local,
                    global: global,
                }
                var t27 _goml_Value = _goml_Func{
                    _0: t26,
                }
                return t27
            default:
                return _goml_Nil{}
            }
        } else {
            return _goml_Nil{}
        }
    case "+":
        var t29 *_goml_vec_Value = eval_args(items, 1, local, global)
        var t30 _goml_Value = apply_builtin("+", t29)
        return t30
    case "-":
        var t31 *_goml_vec_Value = eval_args(items, 1, local, global)
        var t32 _goml_Value = apply_builtin("-", t31)
        return t32
    case "*":
        var t33 *_goml_vec_Value = eval_args(items, 1, local, global)
        var t34 _goml_Value = apply_builtin("*", t33)
        return t34
    case "/":
        var t35 *_goml_vec_Value = eval_args(items, 1, local, global)
        var t36 _goml_Value = apply_builtin("/", t35)
        return t36
    case "=":
        var t37 *_goml_vec_Value = eval_args(items, 1, local, global)
        var t38 _goml_Value = apply_builtin("=", t37)
        return t38
    default:
        var t39 _goml_SExpr = _goml_SExpr_Sym{
            _0: name,
        }
        var f _goml_Value = eval(t39, local, global)
        var args *_goml_vec_Value = eval_args(items, 1, local, global)
        switch f.(type) {
        case _goml_Func:
            var t40 _goml_Lambda = f.(_goml_Func)._0
            var t41 _goml_Value = apply_lambda(t40, args)
            return t41
        default:
            return _goml_Nil{}
        }
    }
}

func eval_begin(items *_goml_vec_SExpr, start int, local *_goml_vec_Binding, global *_goml_ref_Vec_Binding) _goml_Value {
    var i *_goml_ref_int
    var t16 *_goml_ref_int = ref__int(start)
    i = t16
    var last *_goml_ref_Value
    var t15 *_goml_ref_Value = ref__Value(_goml_Nil{})
    last = t15
    Loop_loop0:
    for {
        var t1 int
        var t14 int = ref_get__int(i)
        t1 = t14
        var t2 int
        var t13 int = vec_len__SExpr(items)
        t2 = t13
        var t3 bool = t1 < t2
        if t3 {
            var t4 int
            var t12 int = ref_get__int(i)
            t4 = t12
            var t5 _goml_SExpr = vec_get__SExpr(items, t4)
            var v _goml_Value = eval(t5, local, global)
            ref_set__Value(last, v)
            var t7 int
            var t10 int = ref_get__int(i)
            t7 = t10
            var t8 int = t7 + 1
            ref_set__int(i, t8)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 _goml_Value = ref_get__Value(last)
    return t0
}

func params_from_sexprs(items *_goml_vec_SExpr) *_goml_vec_string {
    var i *_goml_ref_int
    var value int = 0
    var t25 *_goml_ref_int = ref__int(value)
    i = t25
    var acc *_goml_vec_string
    var t24 *_goml_vec_string = vec_new__string()
    acc = t24
    var params *_goml_ref_Vec_string
    var t23 *_goml_ref_Vec_string = ref__Vec_string(acc)
    params = t23
    Loop_loop0:
    for {
        var t1 int
        var t22 int = ref_get__int(i)
        t1 = t22
        var t2 int
        var t21 int = vec_len__SExpr(items)
        t2 = t21
        var t3 bool = t1 < t2
        if t3 {
            var t4 int
            var t20 int = ref_get__int(i)
            t4 = t20
            var t5 _goml_SExpr = vec_get__SExpr(items, t4)
            switch t5.(type) {
            case _goml_SExpr_Sym:
                var t6 string = t5.(_goml_SExpr_Sym)._0
                var t7 *_goml_vec_string
                var t15 *_goml_vec_string = ref_get__Vec_string(params)
                t7 = t15
                var t8 *_goml_vec_string = _goml_Vec_string_pushed(t7, t6)
                ref_set__Vec_string(params, t8)
                var t10 int
                var t13 int = ref_get__int(i)
                t10 = t13
                var t11 int = t10 + 1
                ref_set__int(i, t11)
                continue
            default:
                var t16 int
                var t19 int = ref_get__int(i)
                t16 = t19
                var t17 int = t16 + 1
                ref_set__int(i, t17)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    var t0 *_goml_vec_string = ref_get__Vec_string(params)
    return t0
}

func eval_args(items *_goml_vec_SExpr, start int, local *_goml_vec_Binding, global *_goml_ref_Vec_Binding) *_goml_vec_Value {
    var i *_goml_ref_int
    var t20 *_goml_ref_int = ref__int(start)
    i = t20
    var acc *_goml_vec_Value
    var t19 *_goml_vec_Value = vec_new__Value()
    acc = t19
    var args *_goml_ref_Vec_Value
    var t18 *_goml_ref_Vec_Value = ref__Vec_Value(acc)
    args = t18
    Loop_loop0:
    for {
        var t1 int
        var t17 int = ref_get__int(i)
        t1 = t17
        var t2 int
        var t16 int = vec_len__SExpr(items)
        t2 = t16
        var t3 bool = t1 < t2
        if t3 {
            var t4 int
            var t15 int = ref_get__int(i)
            t4 = t15
            var t5 _goml_SExpr = vec_get__SExpr(items, t4)
            var v _goml_Value = eval(t5, local, global)
            var t6 *_goml_vec_Value
            var t14 *_goml_vec_Value = ref_get__Vec_Value(args)
            t6 = t14
            var t7 *_goml_vec_Value = _goml_Vec_Value_pushed(t6, v)
            ref_set__Vec_Value(args, t7)
            var t9 int
            var t12 int = ref_get__int(i)
            t9 = t12
            var t10 int = t9 + 1
            ref_set__int(i, t10)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 *_goml_vec_Value = ref_get__Vec_Value(args)
    return t0
}

func apply_builtin(name string, args *_goml_vec_Value) _goml_Value {
    switch name {
    case "=":
        var t0 int
        var t16 int = vec_len__Value(args)
        t0 = t16
        var t1 bool = t0 == 2
        if t1 {
            var t2 _goml_Value = vec_get__Value(args, 0)
            var t3 _goml_Value = vec_get__Value(args, 1)
            switch t3.(type) {
            case _goml_Value_Int:
                var t4 int32 = t3.(_goml_Value_Int)._0
                switch t2.(type) {
                case _goml_Value_Int:
                    var t5 int32 = t2.(_goml_Value_Int)._0
                    var t6 bool = t5 == t4
                    var t7 _goml_Value = _goml_Value_Bool{
                        _0: t6,
                    }
                    return t7
                default:
                    var t8 _goml_Value = _goml_Value_Bool{
                        _0: false,
                    }
                    return t8
                }
            case _goml_Value_Bool:
                var t9 bool = t3.(_goml_Value_Bool)._0
                switch t2.(type) {
                case _goml_Value_Bool:
                    var t10 bool = t2.(_goml_Value_Bool)._0
                    var t11 bool = t10 == t9
                    var t12 _goml_Value = _goml_Value_Bool{
                        _0: t11,
                    }
                    return t12
                default:
                    var t13 _goml_Value = _goml_Value_Bool{
                        _0: false,
                    }
                    return t13
                }
            default:
                var t14 _goml_Value = _goml_Value_Bool{
                    _0: false,
                }
                return t14
            }
        } else {
            var t15 _goml_Value = _goml_Value_Bool{
                _0: false,
            }
            return t15
        }
    case "+":
        var i *_goml_ref_int
        var value_1 int = 0
        var t43 *_goml_ref_int = ref__int(value_1)
        i = t43
        var acc *_goml_ref_int32
        var value int32 = 0
        var t42 *_goml_ref_int32 = ref__int32(value)
        acc = t42
        Loop_loop0:
        for {
            var t20 int
            var t41 int = ref_get__int(i)
            t20 = t41
            var t21 int
            var t40 int = vec_len__Value(args)
            t21 = t40
            var t22 bool = t20 < t21
            if t22 {
                var t23 int
                var t39 int = ref_get__int(i)
                t23 = t39
                var t24 _goml_Value = vec_get__Value(args, t23)
                switch t24.(type) {
                case _goml_Value_Int:
                    var t25 int32 = t24.(_goml_Value_Int)._0
                    var t26 int32
                    var t34 int32 = ref_get__int32(acc)
                    t26 = t34
                    var t27 int32 = t26 + t25
                    ref_set__int32(acc, t27)
                    var t29 int
                    var t32 int = ref_get__int(i)
                    t29 = t32
                    var t30 int = t29 + 1
                    ref_set__int(i, t30)
                    continue
                default:
                    var t35 int
                    var t38 int = ref_get__int(i)
                    t35 = t38
                    var t36 int = t35 + 1
                    ref_set__int(i, t36)
                    continue
                }
            } else {
                break Loop_loop0
            }
        }
        var t17 int32
        var t19 int32 = ref_get__int32(acc)
        t17 = t19
        var t18 _goml_Value = _goml_Value_Int{
            _0: t17,
        }
        return t18
    case "*":
        var i_1 *_goml_ref_int = _goml_Ref_isize_new(0)
        var acc_1 *_goml_ref_int32
        var value_2 int32 = 1
        var t69 *_goml_ref_int32 = ref__int32(value_2)
        acc_1 = t69
        Loop_loop1:
        for {
            var t47 int
            var t68 int = ref_get__int(i_1)
            t47 = t68
            var t48 int
            var t67 int = vec_len__Value(args)
            t48 = t67
            var t49 bool = t47 < t48
            if t49 {
                var t50 int
                var t66 int = ref_get__int(i_1)
                t50 = t66
                var t51 _goml_Value = vec_get__Value(args, t50)
                switch t51.(type) {
                case _goml_Value_Int:
                    var t52 int32 = t51.(_goml_Value_Int)._0
                    var t53 int32
                    var t61 int32 = ref_get__int32(acc_1)
                    t53 = t61
                    var t54 int32 = t53 * t52
                    ref_set__int32(acc_1, t54)
                    var t56 int
                    var t59 int = ref_get__int(i_1)
                    t56 = t59
                    var t57 int = t56 + 1
                    ref_set__int(i_1, t57)
                    continue
                default:
                    var t62 int
                    var t65 int = ref_get__int(i_1)
                    t62 = t65
                    var t63 int = t62 + 1
                    ref_set__int(i_1, t63)
                    continue
                }
            } else {
                break Loop_loop1
            }
        }
        var t44 int32
        var t46 int32 = ref_get__int32(acc_1)
        t44 = t46
        var t45 _goml_Value = _goml_Value_Int{
            _0: t44,
        }
        return t45
    case "-":
        var t70 int = _goml_Vec_Value_len(args)
        switch t70 {
        case 1:
            var t71 _goml_Value = vec_get__Value(args, 0)
            switch t71.(type) {
            case _goml_Value_Int:
                var t72 int32 = t71.(_goml_Value_Int)._0
                var t73 int32 = 0 - t72
                var t74 _goml_Value = _goml_Value_Int{
                    _0: t73,
                }
                return t74
            default:
                return _goml_Nil{}
            }
        case 2:
            var t75 _goml_Value = vec_get__Value(args, 0)
            var t76 _goml_Value = vec_get__Value(args, 1)
            switch t76.(type) {
            case _goml_Value_Int:
                var t77 int32 = t76.(_goml_Value_Int)._0
                switch t75.(type) {
                case _goml_Value_Int:
                    var t78 int32 = t75.(_goml_Value_Int)._0
                    var t79 int32 = t78 - t77
                    var t80 _goml_Value = _goml_Value_Int{
                        _0: t79,
                    }
                    return t80
                default:
                    return _goml_Nil{}
                }
            default:
                return _goml_Nil{}
            }
        default:
            return _goml_Nil{}
        }
    case "/":
        var t81 int = _goml_Vec_Value_len(args)
        var t82 bool = t81 == 2
        if t82 {
            var t83 _goml_Value = vec_get__Value(args, 0)
            var t84 _goml_Value = vec_get__Value(args, 1)
            switch t84.(type) {
            case _goml_Value_Int:
                var t85 int32 = t84.(_goml_Value_Int)._0
                switch t83.(type) {
                case _goml_Value_Int:
                    var t86 int32 = t83.(_goml_Value_Int)._0
                    var t87 int32 = t86 / t85
                    var t88 _goml_Value = _goml_Value_Int{
                        _0: t87,
                    }
                    return t88
                default:
                    return _goml_Nil{}
                }
            default:
                return _goml_Nil{}
            }
        } else {
            return _goml_Nil{}
        }
    default:
        return _goml_Nil{}
    }
}

func apply(func_ _goml_Value, args *_goml_vec_Value, global *_goml_ref_Vec_Binding) _goml_Value {
    switch func_.(type) {
    case _goml_Func:
        var t0 _goml_Lambda = func_.(_goml_Func)._0
        var t1 _goml_Value = apply_lambda(t0, args)
        return t1
    default:
        return _goml_Nil{}
    }
}

func apply_lambda(lambda _goml_Lambda, args *_goml_vec_Value) _goml_Value {
    var t0 *_goml_vec_Binding = lambda.env
    var env *_goml_ref_Vec_Binding
    var t33 *_goml_ref_Vec_Binding = ref__Vec_Binding(t0)
    env = t33
    var i *_goml_ref_int
    var value_1 int = 0
    var t32 *_goml_ref_int = ref__int(value_1)
    i = t32
    Loop_loop0:
    for {
        var t6 int
        var t31 int = ref_get__int(i)
        t6 = t31
        var t7 *_goml_vec_string = lambda.params
        var t8 int
        var t30 int = vec_len__string(t7)
        t8 = t30
        var t9 bool = t6 < t8
        var t10 bool
        if t9 {
            var t25 int
            var t29 int = ref_get__int(i)
            t25 = t29
            var t26 int
            var t28 int = vec_len__Value(args)
            t26 = t28
            var t27 bool = t25 < t26
            t10 = t27
        } else {
            t10 = false
        }
        if t10 {
            var t11 *_goml_vec_string = lambda.params
            var t12 int
            var t24 int = ref_get__int(i)
            t12 = t24
            var name string = vec_get__string(t11, t12)
            var t13 int
            var t23 int = ref_get__int(i)
            t13 = t23
            var value _goml_Value = vec_get__Value(args, t13)
            var t14 *_goml_vec_Binding
            var t22 *_goml_vec_Binding = ref_get__Vec_Binding(env)
            t14 = t22
            var t15 _goml_Binding = _goml_Binding{
                name: name,
                value: value,
            }
            var updated *_goml_vec_Binding = _goml_Vec_Binding_pushed(t14, t15)
            ref_set__Vec_Binding(env, updated)
            var t17 int
            var t20 int = ref_get__int(i)
            t17 = t20
            var t18 int = t17 + 1
            ref_set__int(i, t18)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 _goml_SExpr = lambda.body
    var t2 *_goml_vec_Binding
    var t5 *_goml_vec_Binding = ref_get__Vec_Binding(env)
    t2 = t5
    var t3 *_goml_ref_Vec_Binding = lambda.global
    var t4 _goml_Value = eval(t1, t2, t3)
    return t4
}

func main0() struct{} {
    var t0 *_goml_vec_Binding
    var t25 *_goml_vec_Binding = vec_new__Binding()
    t0 = t25
    var global *_goml_ref_Vec_Binding
    var t24 *_goml_ref_Vec_Binding = ref__Vec_Binding(t0)
    global = t24
    var program string = "(begin (define fact (lambda (n) (if (= n 0) 1 (* n (fact (- n 1)))))) (define add3 (lambda (a b c) (+ a (+ b c)))) (fact 6))"
    var t1 *_goml_vec_Token = lex(program)
    var exprs *_goml_vec_SExpr = parse_program(t1)
    var t2 _goml_SExpr = vec_get__SExpr(exprs, 0)
    var t3 *_goml_vec_Binding
    var t23 *_goml_vec_Binding = vec_new__Binding()
    t3 = t23
    var result _goml_Value = eval(t2, t3, global)
    var t4 string
    switch result.(type) {
    case _goml_Value_Int:
        var t19 int32 = result.(_goml_Value_Int)._0
        var t20 string = i32_to_string(t19)
        t4 = t20
    case _goml_Value_Bool:
        var t21 bool = result.(_goml_Value_Bool)._0
        var t22 string = _goml_ToString_bool_to_string(t21)
        t4 = t22
    case _goml_Func:
        t4 = "<lambda>"
    case _goml_Nil:
        t4 = "nil"
    default:
        panic("non-exhaustive match")
    }
    var t17 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t17)
    var t6 *_goml_vec_Token = lex("(add3 10 20 30)")
    var exprs2 *_goml_vec_SExpr = parse_program(t6)
    var t7 _goml_SExpr = vec_get__SExpr(exprs2, 0)
    var t8 *_goml_vec_Binding
    var t16 *_goml_vec_Binding = vec_new__Binding()
    t8 = t16
    var result2 _goml_Value = eval(t7, t8, global)
    var t9 string
    switch result2.(type) {
    case _goml_Value_Int:
        var t12 int32 = result2.(_goml_Value_Int)._0
        var t13 string = i32_to_string(t12)
        t9 = t13
    case _goml_Value_Bool:
        var t14 bool = result2.(_goml_Value_Bool)._0
        var t15 string = _goml_ToString_bool_to_string(t14)
        t9 = t15
    case _goml_Func:
        t9 = "<lambda>"
    case _goml_Nil:
        t9 = "nil"
    default:
        panic("non-exhaustive match")
    }
    var t10 string = _goml_ToString_string_to_string(t9)
    _goml_runtime_core_string_println(t10)
    return struct{}{}
}

func string_len(self string) int {
    var t0 int = _goml_runtime_core_string_len(self)
    return t0
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    var t0 *_goml_ref_int = ref__int(value)
    return t0
}

func _goml_Ref_bool_new(value bool) *_goml_ref_bool {
    var t0 *_goml_ref_bool = ref__bool(value)
    return t0
}

func _goml_Vec_Token_pushed(self *_goml_vec_Token, elem _goml_Token) *_goml_vec_Token {
    var t0 int
    var t11 int = vec_len__Token(self)
    t0 = t11
    var t1 int = t0 + 1
    var result *_goml_vec_Token
    var t10 *_goml_vec_Token = vec_with_capacity__Token(t1)
    result = t10
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t9 int = vec_len__Token(self)
        t3 = t9
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_Token = vec_get__Token(self, index)
            vec_push__Token(result, t5)
            var compound_old int = index
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            index = t6
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__Token(result, elem)
    return result
}

func _goml_Vec_SExpr_pushed(self *_goml_vec_SExpr, elem _goml_SExpr) *_goml_vec_SExpr {
    var t0 int
    var t11 int = vec_len__SExpr(self)
    t0 = t11
    var t1 int = t0 + 1
    var result *_goml_vec_SExpr
    var t10 *_goml_vec_SExpr = vec_with_capacity__SExpr(t1)
    result = t10
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t9 int = vec_len__SExpr(self)
        t3 = t9
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_SExpr = vec_get__SExpr(self, index)
            vec_push__SExpr(result, t5)
            var compound_old int = index
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            index = t6
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__SExpr(result, elem)
    return result
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_Vec_SExpr_len(self *_goml_vec_SExpr) int {
    var t0 int = vec_len__SExpr(self)
    return t0
}

func _goml_Vec_Binding_pushed(self *_goml_vec_Binding, elem _goml_Binding) *_goml_vec_Binding {
    var t0 int
    var t11 int = vec_len__Binding(self)
    t0 = t11
    var t1 int = t0 + 1
    var result *_goml_vec_Binding
    var t10 *_goml_vec_Binding = vec_with_capacity__Binding(t1)
    result = t10
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t9 int = vec_len__Binding(self)
        t3 = t9
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_Binding = vec_get__Binding(self, index)
            vec_push__Binding(result, t5)
            var compound_old int = index
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            index = t6
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__Binding(result, elem)
    return result
}

func _goml_Vec_string_pushed(self *_goml_vec_string, elem string) *_goml_vec_string {
    var t0 int
    var t11 int = vec_len__string(self)
    t0 = t11
    var t1 int = t0 + 1
    var result *_goml_vec_string
    var t10 *_goml_vec_string = vec_with_capacity__string(t1)
    result = t10
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t9 int = vec_len__string(self)
        t3 = t9
        var t4 bool = index < t3
        if t4 {
            var t5 string = vec_get__string(self, index)
            vec_push__string(result, t5)
            var compound_old int = index
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            index = t6
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__string(result, elem)
    return result
}

func _goml_Vec_Value_pushed(self *_goml_vec_Value, elem _goml_Value) *_goml_vec_Value {
    var t0 int
    var t11 int = vec_len__Value(self)
    t0 = t11
    var t1 int = t0 + 1
    var result *_goml_vec_Value
    var t10 *_goml_vec_Value = vec_with_capacity__Value(t1)
    result = t10
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t9 int = vec_len__Value(self)
        t3 = t9
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_Value = vec_get__Value(self, index)
            vec_push__Value(result, t5)
            var compound_old int = index
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            index = t6
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__Value(result, elem)
    return result
}

func _goml_Vec_Value_len(self *_goml_vec_Value) int {
    var t0 int = vec_len__Value(self)
    return t0
}

func string_get_1(value string, index int) rune {
    var t0 _goml_Tuple3_bool_char_int = string_decode_utf8_at(value, index)
    var t1 bool = t0._0
    var t2 rune = t0._1
    if t1 {
        return t2
    } else {
        var t3 rune = _goml_runtime_core_string_get("", -1)
        return t3
    }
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

func _goml_ToString_string_to_string(self string) string {
    return self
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

func string_byte_len(self string) int {
    var t0 int = _goml_runtime_core_string_len(self)
    return t0
}

func utf8_invalid_decode() _goml_Tuple3_bool_char_int {
    var t0 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
    return t0
}

func string_byte_get(self string, index int) uint8 {
    var t0 uint8 = _goml_runtime_core_string_byte_get(self, index)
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

func main() {
    main0()
}
