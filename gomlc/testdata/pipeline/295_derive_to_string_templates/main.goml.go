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

type _goml_Opaque struct {}

type _goml_Counted struct {
    calls *_goml_ref_int
    text string
}

type _goml_Ordering uint8

type _goml_Status interface {
    isStatus()
}

type _goml_Ready struct {}

func (_ _goml_Ready) isStatus() {}

type _goml_Retry struct {
    _0 int
}

func (_ _goml_Retry) isStatus() {}

type _goml_Failed struct {
    _0 int
    _1 string
}

func (_ _goml_Failed) isStatus() {}

type _goml_Unknown struct {}

func (_ _goml_Unknown) isStatus() {}

type _goml_DefaultTuple struct {
    _0 int
}

func (_ _goml_DefaultTuple) isStatus() {}

type _goml_DefaultNamed struct {
    _0 string
}

func (_ _goml_DefaultNamed) isStatus() {}

type _goml_Empty struct {}

func (_ _goml_Empty) isStatus() {}

type _goml_Raw struct {}

func (_ _goml_Raw) isStatus() {}

type _goml_Repeated interface {
    isRepeated()
}

type _goml_Pair struct {
    _0 _goml_Counted
    _1 _goml_Counted
}

func (_ _goml_Pair) isRepeated() {}

type _goml_Ignored struct {
    _0 _goml_Counted
}

func (_ _goml_Ignored) isRepeated() {}

type _goml_Hidden__Opaque struct {
    _p0 string
    _tag uint8
}

type _goml_Mixed__isize struct {
    _p0 int
    _tag uint8
}

func _goml_ToString_Status_to_string(self _goml_Status) string {
    switch self.(type) {
    case _goml_Ready:
        var t0 string = "" + "ready"
        return t0
    case _goml_Retry:
        var t1 int = self.(_goml_Retry)._0
        var formatted string
        var t5 string = __goml_builtin_int_to_string(t1)
        formatted = t5
        var t2 string = "" + "retry after "
        var t3 string = t2 + formatted
        var t4 string = t3 + "s"
        return t4
    case _goml_Failed:
        var t6 string = self.(_goml_Failed)._1
        var t7 string = "" + "错误 "
        var t8 string = t7 + "{"
        var t9 string = t8 + t6
        var t10 string = t9 + "}"
        return t10
    case _goml_Unknown:
        return "Status::Unknown"
    case _goml_DefaultTuple:
        var t11 int = self.(_goml_DefaultTuple)._0
        var t12 string
        var t15 string = __goml_builtin_int_to_string(t11)
        t12 = t15
        var t13 string = "Status::DefaultTuple(" + t12
        var t14 string = t13 + ")"
        return t14
    case _goml_DefaultNamed:
        var t16 string = self.(_goml_DefaultNamed)._0
        var t17 string = "Status::DefaultNamed { " + "value: "
        var t18 string = t17 + t16
        var t19 string = t18 + " }"
        return t19
    case _goml_Empty:
        return ""
    case _goml_Raw:
        var t20 string = "" + "raw\\path "
        var t21 string = t20 + "{"
        var t22 string = t21 + "ok"
        var t23 string = t22 + "}"
        return t23
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Debug_Status_debug(self _goml_Status) string {
    switch self.(type) {
    case _goml_Ready:
        return "Status::Ready"
    case _goml_Retry:
        var t0 int = self.(_goml_Retry)._0
        var t1 string
        var t4 string = _goml_ToString_isize_to_string(t0)
        t1 = t4
        var t2 string = "Status::Retry(" + t1
        var t3 string = t2 + ")"
        return t3
    case _goml_Failed:
        var t5 int = self.(_goml_Failed)._0
        var t6 string = self.(_goml_Failed)._1
        var t7 string = "Status::Failed { " + "code: "
        var t8 string
        var t16 string = _goml_ToString_isize_to_string(t5)
        t8 = t16
        var t9 string = t7 + t8
        var t10 string = t9 + ", "
        var t11 string = t10 + "message: "
        var t12 string
        var t15 string = _goml_ToString_string_to_string(t6)
        t12 = t15
        var t13 string = t11 + t12
        var t14 string = t13 + " }"
        return t14
    case _goml_Unknown:
        return "Status::Unknown"
    case _goml_DefaultTuple:
        var t17 int = self.(_goml_DefaultTuple)._0
        var t18 string
        var t21 string = _goml_ToString_isize_to_string(t17)
        t18 = t21
        var t19 string = "Status::DefaultTuple(" + t18
        var t20 string = t19 + ")"
        return t20
    case _goml_DefaultNamed:
        var t22 string = self.(_goml_DefaultNamed)._0
        var t23 string = "Status::DefaultNamed { " + "value: "
        var t24 string
        var t27 string = _goml_ToString_string_to_string(t22)
        t24 = t27
        var t25 string = t23 + t24
        var t26 string = t25 + " }"
        return t26
    case _goml_Empty:
        return "Status::Empty"
    case _goml_Raw:
        return "Status::Raw"
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_Repeated_to_string(self _goml_Repeated) string {
    switch self.(type) {
    case _goml_Pair:
        var t0 _goml_Counted = self.(_goml_Pair)._0
        var t1 _goml_Counted = self.(_goml_Pair)._1
        var formatted string
        var t17 *_goml_ref_int = t0.calls
        var t18 *_goml_ref_int = t0.calls
        var t19 int = _goml_Ref_isize_get(t18)
        var t20 int = t19 + 1
        _goml_Ref_isize_set(t17, t20)
        var t22 string = t0.text
        var t23 *_goml_ref_int = t0.calls
        var t24 int = _goml_Ref_isize_get(t23)
        var t25 string = isize_to_string(t24)
        var t26 string = t22 + t25
        formatted = t26
        var formatted_1 string
        var t7 *_goml_ref_int = t1.calls
        var t8 *_goml_ref_int = t1.calls
        var t9 int = _goml_Ref_isize_get(t8)
        var t10 int = t9 + 1
        _goml_Ref_isize_set(t7, t10)
        var t12 string = t1.text
        var t13 *_goml_ref_int = t1.calls
        var t14 int = _goml_Ref_isize_get(t13)
        var t15 string = isize_to_string(t14)
        var t16 string = t12 + t15
        formatted_1 = t16
        var t2 string = "" + formatted_1
        var t3 string = t2 + ":"
        var t4 string = t3 + formatted
        var t5 string = t4 + ":"
        var t6 string = t5 + formatted_1
        return t6
    case _goml_Ignored:
        var t27 string = "" + "ignored"
        return t27
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var ready _goml_Status = _goml_Ready{}
    var retry _goml_Status = _goml_Retry{
        _0: 3,
    }
    var failed _goml_Status = _goml_Failed{
        _0: 500,
        _1: "超时",
    }
    println__T_Status(ready)
    println__T_Status(retry)
    var t39 string = _goml_ToString_Status_to_string(failed)
    _goml_runtime_core_string_println(t39)
    var t0 string = _goml_Debug_Status_debug(ready)
    var t37 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t37)
    var unknown _goml_Status = _goml_Unknown{}
    var tuple _goml_Status = _goml_DefaultTuple{
        _0: 7,
    }
    var named _goml_Status = _goml_DefaultNamed{
        _0: "default",
    }
    var empty _goml_Status = _goml_Empty{}
    var raw _goml_Status = _goml_Raw{}
    var t35 string = _goml_ToString_Status_to_string(unknown)
    _goml_runtime_core_string_println(t35)
    var t33 string = _goml_ToString_Status_to_string(tuple)
    _goml_runtime_core_string_println(t33)
    var t31 string = _goml_ToString_Status_to_string(named)
    _goml_runtime_core_string_println(t31)
    var t1 string = _goml_ToString_Status_to_string(empty)
    var t2 bool = t1 == ""
    var t29 string = _goml_ToString_bool_to_string(t2)
    _goml_runtime_core_string_println(t29)
    var t27 string = _goml_ToString_Status_to_string(raw)
    _goml_runtime_core_string_println(t27)
    var hidden _goml_Hidden__Opaque = _goml_Hidden__Opaque{
        _tag: 0,
    }
    var selected _goml_Hidden__Opaque = _goml_Hidden__Opaque{
        _p0: "visible",
        _tag: 1,
    }
    var t25 string = _goml_ToString_Hidden_Opaque_to_string(hidden)
    _goml_runtime_core_string_println(t25)
    var t23 string = _goml_ToString_Hidden_Opaque_to_string(selected)
    _goml_runtime_core_string_println(t23)
    var mixed _goml_Mixed__isize = _goml_Mixed__isize{
        _p0: 9,
        _tag: 1,
    }
    var t21 string = _goml_ToString_Mixed_isize_to_string(mixed)
    _goml_runtime_core_string_println(t21)
    var calls *_goml_ref_int
    var value int = 0
    var t20 *_goml_ref_int = ref__int(value)
    calls = t20
    var t5 _goml_Counted = _goml_Counted{
        calls: calls,
        text: "a",
    }
    var t6 _goml_Counted = _goml_Counted{
        calls: calls,
        text: "b",
    }
    var repeated _goml_Repeated = _goml_Pair{
        _0: t5,
        _1: t6,
    }
    var t18 string = _goml_ToString_Repeated_to_string(repeated)
    _goml_runtime_core_string_println(t18)
    var t7 int
    var t17 int = ref_get__int(calls)
    t7 = t17
    var t15 string = _goml_ToString_isize_to_string(t7)
    _goml_runtime_core_string_println(t15)
    var t8 _goml_Counted = _goml_Counted{
        calls: calls,
        text: "unused",
    }
    var ignored _goml_Repeated = _goml_Ignored{
        _0: t8,
    }
    var t13 string = _goml_ToString_Repeated_to_string(ignored)
    _goml_runtime_core_string_println(t13)
    var t9 int
    var t12 int = ref_get__int(calls)
    t9 = t12
    var t10 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t10)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    var t0 int = ref_get__int(self)
    return t0
}

func _goml_Ref_isize_set(self *_goml_ref_int, value int) struct{} {
    ref_set__int(self, value)
    return struct{}{}
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func println__T_Status(value _goml_Status) struct{} {
    var t0 string = _goml_ToString_Status_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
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

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_ToString_Hidden_Opaque_to_string(self _goml_Hidden__Opaque) string {
    switch self._tag {
    case 0:
        var t0 string = "" + "hidden"
        return t0
    case 1:
        var t1 string = self._p0
        var t2 string = "" + t1
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_Mixed_isize_to_string(self _goml_Mixed__isize) string {
    switch self._tag {
    case 0:
        var t0 string = "" + "hidden"
        return t0
    case 1:
        var t1 int = self._p0
        var t2 string
        var t5 string = __goml_builtin_int_to_string(t1)
        t2 = t5
        var t3 string = "Mixed::Shown(" + t2
        var t4 string = t3 + ")"
        return t4
    default:
        panic("non-exhaustive match")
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
