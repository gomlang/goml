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
    var len_ int = _goml_runtime_core_string_len(text)
    if len_ == 0 {
        return false
    }
    var i *_goml_ref_int
    var value_7 int = 0
    i = ref__int(value_7)
    var saw_digit *_goml_ref_bool
    var value_6 bool = false
    saw_digit = ref__bool(value_6)
    var ok *_goml_ref_bool
    var value_5 bool = true
    ok = ref__bool(value_5)
    var started *_goml_ref_bool
    var value_4 bool = false
    started = ref__bool(value_4)
    Loop_loop0:
    for {
        var t4 bool = ref_get__bool(ok)
        var t5 bool
        if t4 {
            var t32 int = ref_get__int(i)
            t5 = t32 < len_
        } else {
            t5 = false
        }
        if t5 {
            var t6 int = ref_get__int(i)
            var ch rune = string_get_1(text, t6)
            var t7 bool = ref_get__bool(started)
            var t8 bool = !t7
            var t9 bool
            if t8 {
                t9 = ch == 45
            } else {
                t9 = false
            }
            if t9 {
                var value bool = true
                ref_set__bool(started, value)
                var t11 int = ref_get__int(i)
                var t12 int = t11 + 1
                ref_set__int(i, t12)
                continue
            }
            var t16 bool
            if ch >= 48 {
                t16 = ch <= 57
            } else {
                t16 = false
            }
            if t16 {
                var value_2 bool = true
                ref_set__bool(started, value_2)
                var value_1 bool = true
                ref_set__bool(saw_digit, value_1)
                var t19 int = ref_get__int(i)
                var t20 int = t19 + 1
                ref_set__int(i, t20)
                continue
            } else {
                var value_3 bool = false
                ref_set__bool(ok, value_3)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    var t1 bool = ref_get__bool(ok)
    if t1 {
        return ref_get__bool(saw_digit)
    } else {
        return false
    }
}

func parse_int32(text string) int32 {
    var len_ int = string_len(text)
    var i *_goml_ref_int = _goml_Ref_isize_new(0)
    var negative *_goml_ref_bool = _goml_Ref_bool_new(false)
    var started *_goml_ref_bool
    var value_4 bool = false
    started = ref__bool(value_4)
    var acc *_goml_ref_int32
    var value_3 int32 = 0
    acc = ref__int32(value_3)
    Loop_loop0:
    for {
        var t6 int = ref_get__int(i)
        if t6 < len_ {
            var t8 int = ref_get__int(i)
            var ch rune = string_get_1(text, t8)
            var t9 bool = ref_get__bool(started)
            var t10 bool = !t9
            var t11 bool
            if t10 {
                t11 = ch == 45
            } else {
                t11 = false
            }
            if t11 {
                var value_1 bool = true
                ref_set__bool(started, value_1)
                var value bool = true
                ref_set__bool(negative, value)
                var t14 int = ref_get__int(i)
                var t15 int = t14 + 1
                ref_set__int(i, t15)
                continue
            }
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
            var t21 int32 = ref_get__int32(acc)
            var t22 int32 = t21 * 10
            var t23 int32 = t22 + d
            ref_set__int32(acc, t23)
            var t25 int = ref_get__int(i)
            var t26 int = t25 + 1
            ref_set__int(i, t26)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 bool = ref_get__bool(negative)
    if t0 {
        var t1 int32 = ref_get__int32(acc)
        return 0 - t1
    } else {
        return ref_get__int32(acc)
    }
}

func lex_atom(source string, start int) _goml_Tuple2_Token_int {
    var len_ int = _goml_runtime_core_string_len(source)
    var text *_goml_ref_string
    var value_2 string = ""
    text = ref__string(value_2)
    var i *_goml_ref_int = ref__int(start)
    var done *_goml_ref_bool
    var value_1 bool = false
    done = ref__bool(value_1)
    Loop_loop0:
    for {
        var t11 bool = ref_get__bool(done)
        var t12 bool = !t11
        var t13 bool
        if t12 {
            var t34 int = ref_get__int(i)
            t13 = t34 < len_
        } else {
            t13 = false
        }
        if t13 {
            var t14 int = ref_get__int(i)
            var ch rune = string_get_1(source, t14)
            var t15 bool
            var t28 bool = ch == 40
            var t29 bool
            if t28 {
                t29 = true
            } else {
                t29 = ch == 41
            }
            if t29 {
                t15 = true
                if t15 {
                    var value bool = true
                    ref_set__bool(done, value)
                    continue
                } else {
                    var t17 string = ref_get__string(text)
                    var t18 string = char_to_string_1(ch)
                    var t19 string = t17 + t18
                    ref_set__string(text, t19)
                    var t21 int = ref_get__int(i)
                    var t22 int = t21 + 1
                    ref_set__int(i, t22)
                    continue
                }
            } else {
                t15 = ch == 32
                if t15 {
                    var value bool = true
                    ref_set__bool(done, value)
                    continue
                } else {
                    var t17 string = ref_get__string(text)
                    var t18 string = char_to_string_1(ch)
                    var t19 string = t17 + t18
                    ref_set__string(text, t19)
                    var t21 int = ref_get__int(i)
                    var t22 int = t21 + 1
                    ref_set__int(i, t22)
                    continue
                }
            }
        } else {
            break Loop_loop0
        }
    }
    var atom string = ref_get__string(text)
    var t0 _goml_Token
    switch atom {
    case "true":
        t0 = _goml_Token{
            _p2: true,
            _tag: 4,
        }
    case "false":
        t0 = _goml_Token{
            _p2: false,
            _tag: 4,
        }
    default:
        if is_int_text(atom) {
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
    var t1 int = ref_get__int(i)
    return _goml_Tuple2_Token_int{
        _0: t0,
        _1: t1,
    }
}

func lex(source string) *_goml_vec_Token {
    var len_ int = _goml_runtime_core_string_len(source)
    var toks0 *_goml_vec_Token = vec_new__Token()
    var toks *_goml_ref_Vec_Token = ref__Vec_Token(toks0)
    var i *_goml_ref_int
    var value int = 0
    i = ref__int(value)
    Loop_loop0:
    for {
        var t1 int = ref_get__int(i)
        if t1 < len_ {
            var t3 int = ref_get__int(i)
            var ch rune = string_get_1(source, t3)
            switch ch {
            case 40:
                var t4 *_goml_vec_Token = ref_get__Vec_Token(toks)
                var t5 *_goml_vec_Token = _goml_Vec_Token_pushed(t4, _goml_Token{
                    _tag: 0,
                })
                ref_set__Vec_Token(toks, t5)
                var t7 int = ref_get__int(i)
                var t8 int = t7 + 1
                ref_set__int(i, t8)
                continue
            case 41:
                var t13 *_goml_vec_Token = ref_get__Vec_Token(toks)
                var t14 *_goml_vec_Token = _goml_Vec_Token_pushed(t13, _goml_Token{
                    _tag: 1,
                })
                ref_set__Vec_Token(toks, t14)
                var t16 int = ref_get__int(i)
                var t17 int = t16 + 1
                ref_set__int(i, t17)
                continue
            case 32:
                var t22 int = ref_get__int(i)
                var t23 int = t22 + 1
                ref_set__int(i, t23)
                continue
            default:
                var t26 int = ref_get__int(i)
                var t27 _goml_Tuple2_Token_int = lex_atom(source, t26)
                var t28 _goml_Token = t27._0
                var t29 int = t27._1
                var t30 *_goml_vec_Token = ref_get__Vec_Token(toks)
                var t31 *_goml_vec_Token = _goml_Vec_Token_pushed(t30, t28)
                ref_set__Vec_Token(toks, t31)
                ref_set__int(i, t29)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    return ref_get__Vec_Token(toks)
}

func env_lookup(env *_goml_vec_Binding, name string) _goml_Value {
    var t0 int = vec_len__Binding(env)
    var t1 int = t0 - 1
    var i *_goml_ref_int = ref__int(t1)
    var result *_goml_ref_Value = ref__Value(_goml_Nil{})
    var done *_goml_ref_bool
    var value_1 bool = false
    done = ref__bool(value_1)
    Loop_loop0:
    for {
        var t3 bool = ref_get__bool(done)
        var t4 bool = !t3
        var t5 bool
        if t4 {
            var t18 int = ref_get__int(i)
            t5 = t18 >= 0
        } else {
            t5 = false
        }
        if t5 {
            var t6 int = ref_get__int(i)
            var binding _goml_Binding = vec_get__Binding(env, t6)
            var t7 string = binding.name
            if t7 == name {
                var t9 _goml_Value = binding.value
                ref_set__Value(result, t9)
                var value bool = true
                ref_set__bool(done, value)
                continue
            } else {
                var t13 int = ref_get__int(i)
                var t14 int = t13 - 1
                ref_set__int(i, t14)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    return ref_get__Value(result)
}

func parse_list(tokens *_goml_vec_Token, start int) _goml_Tuple2_9Vec_SExpr_int {
    var acc *_goml_vec_SExpr = vec_new__SExpr()
    var exprs *_goml_ref_Vec_SExpr = ref__Vec_SExpr(acc)
    var i *_goml_ref_int = ref__int(start)
    var done *_goml_ref_bool
    var value_1 bool = false
    done = ref__bool(value_1)
    Loop_loop0:
    for {
        var t5 bool = ref_get__bool(done)
        var t6 bool = !t5
        var t7 bool
        if t6 {
            var t28 int = ref_get__int(i)
            var t29 int = vec_len__Token(tokens)
            t7 = t28 < t29
        } else {
            t7 = false
        }
        if t7 {
            var t8 int = ref_get__int(i)
            var t9 _goml_Token = vec_get__Token(tokens, t8)
            if t9._tag == 1 {
                var value bool = true
                ref_set__bool(done, value)
                var t11 int = ref_get__int(i)
                var t12 int = t11 + 1
                ref_set__int(i, t12)
                continue
            } else {
                var t16 int = ref_get__int(i)
                var t17 _goml_Tuple2_SExpr_int = parse_expr(tokens, t16)
                var t18 _goml_SExpr = t17._0
                var t19 int = t17._1
                var t20 *_goml_vec_SExpr = ref_get__Vec_SExpr(exprs)
                var t21 *_goml_vec_SExpr = _goml_Vec_SExpr_pushed(t20, t18)
                ref_set__Vec_SExpr(exprs, t21)
                ref_set__int(i, t19)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    var t0 *_goml_vec_SExpr = ref_get__Vec_SExpr(exprs)
    var t1 int = ref_get__int(i)
    return _goml_Tuple2_9Vec_SExpr_int{
        _0: t0,
        _1: t1,
    }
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
        return _goml_Tuple2_SExpr_int{
            _0: t5,
            _1: t4,
        }
    case 1:
        var t7 _goml_SExpr = _goml_SExpr_Sym{
            _0: ")",
        }
        var t8 int = start + 1
        return _goml_Tuple2_SExpr_int{
            _0: t7,
            _1: t8,
        }
    case 2:
        var t10 string = t0._p0
        var t11 _goml_SExpr = _goml_SExpr_Sym{
            _0: t10,
        }
        var t12 int = start + 1
        return _goml_Tuple2_SExpr_int{
            _0: t11,
            _1: t12,
        }
    case 3:
        var t14 int32 = t0._p1
        var t15 _goml_SExpr = _goml_SExpr_Int{
            _0: t14,
        }
        var t16 int = start + 1
        return _goml_Tuple2_SExpr_int{
            _0: t15,
            _1: t16,
        }
    case 4:
        var t18 bool = t0._p2
        var t19 _goml_SExpr = _goml_SExpr_Bool{
            _0: t18,
        }
        var t20 int = start + 1
        return _goml_Tuple2_SExpr_int{
            _0: t19,
            _1: t20,
        }
    default:
        panic("non-exhaustive match")
    }
}

func parse_program(tokens *_goml_vec_Token) *_goml_vec_SExpr {
    var i *_goml_ref_int
    var value int = 0
    i = ref__int(value)
    var acc *_goml_vec_SExpr = vec_new__SExpr()
    var exprs *_goml_ref_Vec_SExpr = ref__Vec_SExpr(acc)
    Loop_loop0:
    for {
        var t1 int = ref_get__int(i)
        var t2 int = vec_len__Token(tokens)
        if t1 < t2 {
            var t4 int = ref_get__int(i)
            var t5 _goml_Tuple2_SExpr_int = parse_expr(tokens, t4)
            var t6 _goml_SExpr = t5._0
            var t7 int = t5._1
            var t8 *_goml_vec_SExpr = ref_get__Vec_SExpr(exprs)
            var t9 *_goml_vec_SExpr = _goml_Vec_SExpr_pushed(t8, t6)
            ref_set__Vec_SExpr(exprs, t9)
            ref_set__int(i, t7)
            continue
        } else {
            break Loop_loop0
        }
    }
    return ref_get__Vec_SExpr(exprs)
}

func eval(expr _goml_SExpr, local *_goml_vec_Binding, global *_goml_ref_Vec_Binding) _goml_Value {
    switch matched := expr.(type) {
    case _goml_SExpr_Int:
        var t0 int32 = matched._0
        return _goml_Value_Int{
            _0: t0,
        }
    case _goml_SExpr_Bool:
        var t2 bool = matched._0
        return _goml_Value_Bool{
            _0: t2,
        }
    case _goml_SExpr_Sym:
        var t4 string = matched._0
        var t5 *_goml_vec_Binding = ref_get__Vec_Binding(global)
        var t6 _goml_Value = env_lookup(local, t4)
        if _, ok := t6.(_goml_Nil); ok {
            return env_lookup(t5, t4)
        } else {
            return t6
        }
    case _goml_List:
        var t9 *_goml_vec_SExpr = matched._0
        var t10 int = _goml_Vec_SExpr_len(t9)
        if t10 == 0 {
            return _goml_Nil{}
        }
        var head _goml_SExpr = vec_get__SExpr(t9, 0)
        if matched_2, ok_1 := head.(_goml_SExpr_Sym); ok_1 {
            var t12 string = matched_2._0
            return eval_list_sym(t12, t9, local, global)
        } else {
            var f _goml_Value = eval(head, local, global)
            var args *_goml_vec_Value = eval_args(t9, 1, local, global)
            return apply(f, args, global)
        }
    default:
        panic("non-exhaustive match")
    }
}

func eval_list_sym(name string, items *_goml_vec_SExpr, local *_goml_vec_Binding, global *_goml_ref_Vec_Binding) _goml_Value {
    switch name {
    case "begin":
        return eval_begin(items, 1, local, global)
    case "define":
        var t1 int = vec_len__SExpr(items)
        if t1 == 3 {
            var t3 _goml_SExpr = vec_get__SExpr(items, 1)
            if matched, ok := t3.(_goml_SExpr_Sym); ok {
                var t4 string = matched._0
                var t5 _goml_SExpr = vec_get__SExpr(items, 2)
                var value _goml_Value = eval(t5, local, global)
                var env *_goml_vec_Binding = ref_get__Vec_Binding(global)
                var t6 _goml_Binding = _goml_Binding{
                    name: t4,
                    value: value,
                }
                var updated *_goml_vec_Binding = _goml_Vec_Binding_pushed(env, t6)
                ref_set__Vec_Binding(global, updated)
                return value
            } else {
                return _goml_Nil{}
            }
        } else {
            return _goml_Nil{}
        }
    case "if":
        var t10 int = vec_len__SExpr(items)
        if t10 == 4 {
            var t12 _goml_SExpr = vec_get__SExpr(items, 1)
            var cond _goml_Value = eval(t12, local, global)
            var t13 bool
            switch matched_1 := cond.(type) {
            case _goml_Value_Int:
                var t18 int32 = matched_1._0
                t13 = t18 != 0
            case _goml_Value_Bool:
                t13 = matched_1._0
            case _goml_Func:
                t13 = true
            case _goml_Nil:
                t13 = false
            default:
                panic("non-exhaustive match")
            }
            if t13 {
                var t14 _goml_SExpr = vec_get__SExpr(items, 2)
                return eval(t14, local, global)
            } else {
                var t16 _goml_SExpr = vec_get__SExpr(items, 3)
                return eval(t16, local, global)
            }
        } else {
            return _goml_Nil{}
        }
    case "lambda":
        var t22 int = vec_len__SExpr(items)
        if t22 == 3 {
            var t24 _goml_SExpr = vec_get__SExpr(items, 1)
            if matched_2, ok_1 := t24.(_goml_List); ok_1 {
                var t25 *_goml_vec_SExpr = matched_2._0
                var params *_goml_vec_string = params_from_sexprs(t25)
                var body _goml_SExpr = vec_get__SExpr(items, 2)
                var t26 _goml_Lambda = _goml_Lambda{
                    params: params,
                    body: body,
                    env: local,
                    global: global,
                }
                return _goml_Func{
                    _0: t26,
                }
            } else {
                return _goml_Nil{}
            }
        } else {
            return _goml_Nil{}
        }
    case "+":
        var t29 *_goml_vec_Value = eval_args(items, 1, local, global)
        return apply_builtin("+", t29)
    case "-":
        var t31 *_goml_vec_Value = eval_args(items, 1, local, global)
        return apply_builtin("-", t31)
    case "*":
        var t33 *_goml_vec_Value = eval_args(items, 1, local, global)
        return apply_builtin("*", t33)
    case "/":
        var t35 *_goml_vec_Value = eval_args(items, 1, local, global)
        return apply_builtin("/", t35)
    case "=":
        var t37 *_goml_vec_Value = eval_args(items, 1, local, global)
        return apply_builtin("=", t37)
    default:
        var t39 _goml_SExpr = _goml_SExpr_Sym{
            _0: name,
        }
        var f _goml_Value = eval(t39, local, global)
        var args *_goml_vec_Value = eval_args(items, 1, local, global)
        if matched_3, ok_2 := f.(_goml_Func); ok_2 {
            var t40 _goml_Lambda = matched_3._0
            return apply_lambda(t40, args)
        } else {
            return _goml_Nil{}
        }
    }
}

func eval_begin(items *_goml_vec_SExpr, start int, local *_goml_vec_Binding, global *_goml_ref_Vec_Binding) _goml_Value {
    var i *_goml_ref_int = ref__int(start)
    var last *_goml_ref_Value = ref__Value(_goml_Nil{})
    Loop_loop0:
    for {
        var t1 int = ref_get__int(i)
        var t2 int = vec_len__SExpr(items)
        if t1 < t2 {
            var t4 int = ref_get__int(i)
            var t5 _goml_SExpr = vec_get__SExpr(items, t4)
            var v _goml_Value = eval(t5, local, global)
            ref_set__Value(last, v)
            var t7 int = ref_get__int(i)
            var t8 int = t7 + 1
            ref_set__int(i, t8)
            continue
        } else {
            break Loop_loop0
        }
    }
    return ref_get__Value(last)
}

func params_from_sexprs(items *_goml_vec_SExpr) *_goml_vec_string {
    var i *_goml_ref_int
    var value int = 0
    i = ref__int(value)
    var acc *_goml_vec_string = vec_new__string()
    var params *_goml_ref_Vec_string = ref__Vec_string(acc)
    Loop_loop0:
    for {
        var t1 int = ref_get__int(i)
        var t2 int = vec_len__SExpr(items)
        if t1 < t2 {
            var t4 int = ref_get__int(i)
            var t5 _goml_SExpr = vec_get__SExpr(items, t4)
            if matched, ok := t5.(_goml_SExpr_Sym); ok {
                var t6 string = matched._0
                var t7 *_goml_vec_string = ref_get__Vec_string(params)
                var t8 *_goml_vec_string = _goml_Vec_string_pushed(t7, t6)
                ref_set__Vec_string(params, t8)
                var t10 int = ref_get__int(i)
                var t11 int = t10 + 1
                ref_set__int(i, t11)
                continue
            } else {
                var t16 int = ref_get__int(i)
                var t17 int = t16 + 1
                ref_set__int(i, t17)
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    return ref_get__Vec_string(params)
}

func eval_args(items *_goml_vec_SExpr, start int, local *_goml_vec_Binding, global *_goml_ref_Vec_Binding) *_goml_vec_Value {
    var i *_goml_ref_int = ref__int(start)
    var acc *_goml_vec_Value = vec_new__Value()
    var args *_goml_ref_Vec_Value = ref__Vec_Value(acc)
    Loop_loop0:
    for {
        var t1 int = ref_get__int(i)
        var t2 int = vec_len__SExpr(items)
        if t1 < t2 {
            var t4 int = ref_get__int(i)
            var t5 _goml_SExpr = vec_get__SExpr(items, t4)
            var v _goml_Value = eval(t5, local, global)
            var t6 *_goml_vec_Value = ref_get__Vec_Value(args)
            var t7 *_goml_vec_Value = _goml_Vec_Value_pushed(t6, v)
            ref_set__Vec_Value(args, t7)
            var t9 int = ref_get__int(i)
            var t10 int = t9 + 1
            ref_set__int(i, t10)
            continue
        } else {
            break Loop_loop0
        }
    }
    return ref_get__Vec_Value(args)
}

func apply_builtin(name string, args *_goml_vec_Value) _goml_Value {
    switch name {
    case "=":
        var t0 int = vec_len__Value(args)
        if t0 == 2 {
            var t2 _goml_Value = vec_get__Value(args, 0)
            var t3 _goml_Value = vec_get__Value(args, 1)
            switch matched := t3.(type) {
            case _goml_Value_Int:
                var t4 int32 = matched._0
                if matched_1, ok := t2.(_goml_Value_Int); ok {
                    var t5 int32 = matched_1._0
                    var t6 bool = t5 == t4
                    return _goml_Value_Bool{
                        _0: t6,
                    }
                } else {
                    return _goml_Value_Bool{
                        _0: false,
                    }
                }
            case _goml_Value_Bool:
                var t9 bool = matched._0
                if matched_2, ok_1 := t2.(_goml_Value_Bool); ok_1 {
                    var t10 bool = matched_2._0
                    var t11 bool = t10 == t9
                    return _goml_Value_Bool{
                        _0: t11,
                    }
                } else {
                    return _goml_Value_Bool{
                        _0: false,
                    }
                }
            default:
                return _goml_Value_Bool{
                    _0: false,
                }
            }
        } else {
            return _goml_Value_Bool{
                _0: false,
            }
        }
    case "+":
        var i *_goml_ref_int
        var value_1 int = 0
        i = ref__int(value_1)
        var acc *_goml_ref_int32
        var value int32 = 0
        acc = ref__int32(value)
        Loop_loop0:
        for {
            var t20 int = ref_get__int(i)
            var t21 int = vec_len__Value(args)
            if t20 < t21 {
                var t23 int = ref_get__int(i)
                var t24 _goml_Value = vec_get__Value(args, t23)
                if matched_3, ok_2 := t24.(_goml_Value_Int); ok_2 {
                    var t25 int32 = matched_3._0
                    var t26 int32 = ref_get__int32(acc)
                    var t27 int32 = t26 + t25
                    ref_set__int32(acc, t27)
                    var t29 int = ref_get__int(i)
                    var t30 int = t29 + 1
                    ref_set__int(i, t30)
                    continue
                } else {
                    var t35 int = ref_get__int(i)
                    var t36 int = t35 + 1
                    ref_set__int(i, t36)
                    continue
                }
            } else {
                break Loop_loop0
            }
        }
        var t17 int32 = ref_get__int32(acc)
        return _goml_Value_Int{
            _0: t17,
        }
    case "*":
        var i_1 *_goml_ref_int = _goml_Ref_isize_new(0)
        var acc_1 *_goml_ref_int32
        var value_2 int32 = 1
        acc_1 = ref__int32(value_2)
        Loop_loop1:
        for {
            var t47 int = ref_get__int(i_1)
            var t48 int = vec_len__Value(args)
            if t47 < t48 {
                var t50 int = ref_get__int(i_1)
                var t51 _goml_Value = vec_get__Value(args, t50)
                if matched_4, ok_3 := t51.(_goml_Value_Int); ok_3 {
                    var t52 int32 = matched_4._0
                    var t53 int32 = ref_get__int32(acc_1)
                    var t54 int32 = t53 * t52
                    ref_set__int32(acc_1, t54)
                    var t56 int = ref_get__int(i_1)
                    var t57 int = t56 + 1
                    ref_set__int(i_1, t57)
                    continue
                } else {
                    var t62 int = ref_get__int(i_1)
                    var t63 int = t62 + 1
                    ref_set__int(i_1, t63)
                    continue
                }
            } else {
                break Loop_loop1
            }
        }
        var t44 int32 = ref_get__int32(acc_1)
        return _goml_Value_Int{
            _0: t44,
        }
    case "-":
        var t70 int = _goml_Vec_Value_len(args)
        switch t70 {
        case 1:
            var t71 _goml_Value = vec_get__Value(args, 0)
            if matched_5, ok_4 := t71.(_goml_Value_Int); ok_4 {
                var t72 int32 = matched_5._0
                var t73 int32 = 0 - t72
                return _goml_Value_Int{
                    _0: t73,
                }
            } else {
                return _goml_Nil{}
            }
        case 2:
            var t75 _goml_Value = vec_get__Value(args, 0)
            var t76 _goml_Value = vec_get__Value(args, 1)
            if matched_6, ok_6 := t76.(_goml_Value_Int); ok_6 {
                var t77 int32 = matched_6._0
                if matched_7, ok_5 := t75.(_goml_Value_Int); ok_5 {
                    var t78 int32 = matched_7._0
                    var t79 int32 = t78 - t77
                    return _goml_Value_Int{
                        _0: t79,
                    }
                } else {
                    return _goml_Nil{}
                }
            } else {
                return _goml_Nil{}
            }
        default:
            return _goml_Nil{}
        }
    case "/":
        var t81 int = _goml_Vec_Value_len(args)
        if t81 == 2 {
            var t83 _goml_Value = vec_get__Value(args, 0)
            var t84 _goml_Value = vec_get__Value(args, 1)
            if matched_8, ok_8 := t84.(_goml_Value_Int); ok_8 {
                var t85 int32 = matched_8._0
                if matched_9, ok_7 := t83.(_goml_Value_Int); ok_7 {
                    var t86 int32 = matched_9._0
                    var t87 int32 = t86 / t85
                    return _goml_Value_Int{
                        _0: t87,
                    }
                } else {
                    return _goml_Nil{}
                }
            } else {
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
    if matched, ok := func_.(_goml_Func); ok {
        var t0 _goml_Lambda = matched._0
        return apply_lambda(t0, args)
    } else {
        return _goml_Nil{}
    }
}

func apply_lambda(lambda _goml_Lambda, args *_goml_vec_Value) _goml_Value {
    var t0 *_goml_vec_Binding = lambda.env
    var env *_goml_ref_Vec_Binding = ref__Vec_Binding(t0)
    var i *_goml_ref_int
    var value_1 int = 0
    i = ref__int(value_1)
    Loop_loop0:
    for {
        var t6 int = ref_get__int(i)
        var t7 *_goml_vec_string = lambda.params
        var t8 int = vec_len__string(t7)
        var t9 bool = t6 < t8
        var t10 bool
        if t9 {
            var t25 int = ref_get__int(i)
            var t26 int = vec_len__Value(args)
            t10 = t25 < t26
        } else {
            t10 = false
        }
        if t10 {
            var t11 *_goml_vec_string = lambda.params
            var t12 int = ref_get__int(i)
            var name string = vec_get__string(t11, t12)
            var t13 int = ref_get__int(i)
            var value _goml_Value = vec_get__Value(args, t13)
            var t14 *_goml_vec_Binding = ref_get__Vec_Binding(env)
            var t15 _goml_Binding = _goml_Binding{
                name: name,
                value: value,
            }
            var updated *_goml_vec_Binding = _goml_Vec_Binding_pushed(t14, t15)
            ref_set__Vec_Binding(env, updated)
            var t17 int = ref_get__int(i)
            var t18 int = t17 + 1
            ref_set__int(i, t18)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 _goml_SExpr = lambda.body
    var t2 *_goml_vec_Binding = ref_get__Vec_Binding(env)
    var t3 *_goml_ref_Vec_Binding = lambda.global
    return eval(t1, t2, t3)
}

func main0() struct{} {
    var t0 *_goml_vec_Binding = vec_new__Binding()
    var global *_goml_ref_Vec_Binding = ref__Vec_Binding(t0)
    var program string = "(begin (define fact (lambda (n) (if (= n 0) 1 (* n (fact (- n 1)))))) (define add3 (lambda (a b c) (+ a (+ b c)))) (fact 6))"
    var t1 *_goml_vec_Token = lex(program)
    var exprs *_goml_vec_SExpr = parse_program(t1)
    var t2 _goml_SExpr = vec_get__SExpr(exprs, 0)
    var t3 *_goml_vec_Binding = vec_new__Binding()
    var result _goml_Value = eval(t2, t3, global)
    var t4 string
    switch matched := result.(type) {
    case _goml_Value_Int:
        var t19 int32 = matched._0
        t4 = i32_to_string(t19)
    case _goml_Value_Bool:
        var t21 bool = matched._0
        t4 = _goml_ToString_bool_to_string(t21)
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
    var t8 *_goml_vec_Binding = vec_new__Binding()
    var result2 _goml_Value = eval(t7, t8, global)
    var t9 string
    switch matched_1 := result2.(type) {
    case _goml_Value_Int:
        var t12 int32 = matched_1._0
        t9 = i32_to_string(t12)
    case _goml_Value_Bool:
        var t14 bool = matched_1._0
        t9 = _goml_ToString_bool_to_string(t14)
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
    return _goml_runtime_core_string_len(self)
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    return ref__int(value)
}

func _goml_Ref_bool_new(value bool) *_goml_ref_bool {
    return ref__bool(value)
}

func _goml_Vec_Token_pushed(self *_goml_vec_Token, elem _goml_Token) *_goml_vec_Token {
    var t0 int = vec_len__Token(self)
    var t1 int = t0 + 1
    var result *_goml_vec_Token = vec_with_capacity__Token(t1)
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = vec_len__Token(self)
        if index < t3 {
            var t5 _goml_Token = vec_get__Token(self, index)
            vec_push__Token(result, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__Token(result, elem)
    return result
}

func _goml_Vec_SExpr_pushed(self *_goml_vec_SExpr, elem _goml_SExpr) *_goml_vec_SExpr {
    var t0 int = vec_len__SExpr(self)
    var t1 int = t0 + 1
    var result *_goml_vec_SExpr = vec_with_capacity__SExpr(t1)
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = vec_len__SExpr(self)
        if index < t3 {
            var t5 _goml_SExpr = vec_get__SExpr(self, index)
            vec_push__SExpr(result, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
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
    return signed_decimal_string(t0)
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
}

func _goml_Vec_SExpr_len(self *_goml_vec_SExpr) int {
    return vec_len__SExpr(self)
}

func _goml_Vec_Binding_pushed(self *_goml_vec_Binding, elem _goml_Binding) *_goml_vec_Binding {
    var t0 int = vec_len__Binding(self)
    var t1 int = t0 + 1
    var result *_goml_vec_Binding = vec_with_capacity__Binding(t1)
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = vec_len__Binding(self)
        if index < t3 {
            var t5 _goml_Binding = vec_get__Binding(self, index)
            vec_push__Binding(result, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__Binding(result, elem)
    return result
}

func _goml_Vec_string_pushed(self *_goml_vec_string, elem string) *_goml_vec_string {
    var t0 int = vec_len__string(self)
    var t1 int = t0 + 1
    var result *_goml_vec_string = vec_with_capacity__string(t1)
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = vec_len__string(self)
        if index < t3 {
            var t5 string = vec_get__string(self, index)
            vec_push__string(result, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__string(result, elem)
    return result
}

func _goml_Vec_Value_pushed(self *_goml_vec_Value, elem _goml_Value) *_goml_vec_Value {
    var t0 int = vec_len__Value(self)
    var t1 int = t0 + 1
    var result *_goml_vec_Value = vec_with_capacity__Value(t1)
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = vec_len__Value(self)
        if index < t3 {
            var t5 _goml_Value = vec_get__Value(self, index)
            vec_push__Value(result, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__Value(result, elem)
    return result
}

func _goml_Vec_Value_len(self *_goml_vec_Value) int {
    return vec_len__Value(self)
}

func string_get_1(value string, index int) rune {
    var t0 _goml_Tuple3_bool_char_int = string_decode_utf8_at(value, index)
    var t1 bool = t0._0
    var t2 rune = t0._1
    if t1 {
        return t2
    } else {
        return _goml_runtime_core_string_get("", -1)
    }
}

func char_to_string_1(value rune) string {
    var t0 uint32 = uint32(rune(value))
    var t1 bool
    if t0 <= 1114111 {
        var t5 bool = t0 >= 55296
        var t6 bool
        if t5 {
            t6 = t0 <= 57343
        } else {
            t6 = false
        }
        t1 = !t6
    } else {
        t1 = false
    }
    if t1 {
        return _goml_runtime_core_char_to_string(value)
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

func string_byte_len(self string) int {
    return _goml_runtime_core_string_len(self)
}

func utf8_invalid_decode() _goml_Tuple3_bool_char_int {
    return _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
}

func string_byte_get(self string, index int) uint8 {
    return _goml_runtime_core_string_byte_get(self, index)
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

func main() {
    main0()
}
