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

type _goml_ref_NoDefault struct {
    value _goml_NoDefault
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

type _goml_Settings struct {
    enabled bool
    retries int
    label string
}

type _goml_NoDefault struct {
    value int
}

type _goml_Empty struct {}

type _goml_PairDefaults__isize struct {
    first int
    second int
    nested _goml_Option__isize
}

type _goml_Ordering uint8

type _goml_State struct {
    _p0 int
    _tag uint8
}

type _goml_Message interface {
    isMessage()
}

type _goml_Message_Data struct {
    _0 string
    _1 int
}

func (_ _goml_Message_Data) isMessage() {}

type _goml_Message_Empty struct {}

func (_ _goml_Message_Empty) isMessage() {}

type _goml_Event interface {
    isEvent()
}

type _goml_Event_Data struct {
    _0 string
    _1 int
}

func (_ _goml_Event_Data) isEvent() {}

type _goml_Event_Empty struct {}

func (_ _goml_Event_Empty) isEvent() {}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Lazy__NoDefault struct {
    _p0 _goml_NoDefault
    _tag uint8
}

type _goml_Selected__isize interface {
    isSelected__isize()
}

type _goml_Values struct {
    _0 int
    _1 int
}

func (_ _goml_Values) isSelected__isize() {}

type _goml_Ignored struct {
    _0 *_goml_ref_NoDefault
}

func (_ _goml_Ignored) isSelected__isize() {}

func _goml_PartialEq_Settings_eq(self _goml_Settings, other _goml_Settings) bool {
    var t0 bool
    var t8 bool = self.enabled
    var t9 bool = other.enabled
    var t10 bool = t8 == t9
    t0 = t10
    var t1 bool
    if t0 {
        var t5 int = self.retries
        var t6 int = other.retries
        var t7 bool = t5 == t6
        t1 = t7
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = self.label
        var t3 string = other.label
        var t4 bool = t2 == t3
        return t4
    } else {
        return false
    }
}

func _goml_Default_Settings_default() _goml_Settings {
    var t0 bool
    t0 = false
    var t1 int
    t1 = 0
    var t2 string
    t2 = ""
    var t3 _goml_Settings = _goml_Settings{
        enabled: t0,
        retries: t1,
        label: t2,
    }
    return t3
}

func _goml_Debug_Settings_debug(self _goml_Settings) string {
    var t0 bool = self.enabled
    var t1 int = self.retries
    var t2 string = self.label
    var t3 string = "Settings { " + "enabled: "
    var t4 string
    var t17 string = _goml_ToString_bool_to_string(t0)
    t4 = t17
    var t5 string = t3 + t4
    var t6 string = t5 + ", "
    var t7 string = t6 + "retries: "
    var t8 string
    var t16 string = _goml_ToString_isize_to_string(t1)
    t8 = t16
    var t9 string = t7 + t8
    var t10 string = t9 + ", "
    var t11 string = t10 + "label: "
    var t12 string
    var t15 string = _goml_ToString_string_to_string(t2)
    t12 = t15
    var t13 string = t11 + t12
    var t14 string = t13 + " }"
    return t14
}

func _goml_Default_Empty_default() _goml_Empty {
    var t0 _goml_Empty = _goml_Empty{}
    return t0
}

func _goml_Debug_Empty_debug(self _goml_Empty) string {
    return "Empty {}"
}

func _goml_Debug_State_debug(self _goml_State) string {
    switch self._tag {
    case 0:
        return "State::Idle"
    case 1:
        var t0 int = self._p0
        var t1 string
        var t4 string = _goml_ToString_isize_to_string(t0)
        t1 = t4
        var t2 string = "State::Running(" + t1
        var t3 string = t2 + ")"
        return t3
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Debug_Message_debug(self _goml_Message) string {
    switch self.(type) {
    case _goml_Message_Data:
        var t0 string = self.(_goml_Message_Data)._0
        var t1 int = self.(_goml_Message_Data)._1
        var t2 string
        var t9 string = _goml_ToString_string_to_string(t0)
        t2 = t9
        var t3 string = "Message::Data(" + t2
        var t4 string = t3 + ", "
        var t5 string
        var t8 string = _goml_ToString_isize_to_string(t1)
        t5 = t8
        var t6 string = t4 + t5
        var t7 string = t6 + ")"
        return t7
    case _goml_Message_Empty:
        return "Message::Empty"
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var settings _goml_Settings = _goml_Default_Settings_default()
    var t0 string = _goml_Debug_Settings_debug(settings)
    println__T_string(t0)
    var t1 _goml_Settings = _goml_Settings{
        enabled: false,
        retries: 0,
        label: "",
    }
    var t2 bool = _goml_PartialEq_Settings_eq(settings, t1)
    var t3 string = _goml_ToString_bool_to_string(t2)
    println__T_string(t3)
    var empty _goml_Empty = _goml_Default_Empty_default()
    var t4 string = _goml_Debug_Empty_debug(empty)
    println__T_string(t4)
    var pair _goml_PairDefaults__isize = _goml_Default_PairDefaults_isize_default()
    var t5 int = pair.first
    var t6 int = pair.second
    var t7 int = t5 + t6
    var t8 string = isize_to_string(t7)
    println__T_string(t8)
    var t9 _goml_Option__isize = pair.nested
    var t10 bool = _goml_Option_isize_is_none(t9)
    var t11 string
    var t50 string = _goml_runtime_core_bool_to_string(t10)
    t11 = t50
    println__T_string(t11)
    var state _goml_State
    state = _goml_State{
        _tag: 0,
    }
    var t12 string = _goml_Debug_State_debug(state)
    var t48 string = _goml_ToString_string_to_string(t12)
    _goml_runtime_core_string_println(t48)
    var message _goml_Message
    var t45 string = _goml_Default_string_default()
    var t46 int = _goml_Default_isize_default()
    var t47 _goml_Message = _goml_Message_Data{
        _0: t45,
        _1: t46,
    }
    message = t47
    var t13 string = _goml_Debug_Message_debug(message)
    var t43 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t43)
    var event _goml_Event
    var t40 string = _goml_Default_string_default()
    var t41 int = _goml_Default_isize_default()
    var t42 _goml_Event = _goml_Event_Data{
        _0: t40,
        _1: t41,
    }
    event = t42
    var t14 string
    switch event.(type) {
    case _goml_Event_Data:
        var t30 string = event.(_goml_Event_Data)._0
        var t31 int = event.(_goml_Event_Data)._1
        var t32 string = "Event::Data { " + "name: "
        var t33 string = _goml_Debug_string_debug(t30)
        var t34 string = t32 + t33
        var t35 string = t34 + ", "
        var t36 string = t35 + "count: "
        var t37 string = _goml_Debug_isize_debug(t31)
        var t38 string = t36 + t37
        var t39 string = t38 + " }"
        t14 = t39
    case _goml_Event_Empty:
        t14 = "Event::Empty"
    default:
        panic("non-exhaustive match")
    }
    var t28 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t28)
    var lazy _goml_Lazy__NoDefault
    lazy = _goml_Lazy__NoDefault{
        _tag: 0,
    }
    var t15 string
    switch lazy._tag {
    case 0:
        t15 = "empty"
    case 1:
        t15 = "value"
    default:
        panic("non-exhaustive match")
    }
    var t26 string = _goml_ToString_string_to_string(t15)
    _goml_runtime_core_string_println(t26)
    var selected _goml_Selected__isize
    var t23 int = _goml_Default_isize_default()
    var t24 int = _goml_Default_isize_default()
    var t25 _goml_Selected__isize = _goml_Values{
        _0: t23,
        _1: t24,
    }
    selected = t25
    var t16 string
    switch selected.(type) {
    case _goml_Values:
        var t19 int = selected.(_goml_Values)._0
        var t20 int = selected.(_goml_Values)._1
        var t21 int = t19 + t20
        var t22 string = __goml_builtin_int_to_string(t21)
        t16 = t22
    case _goml_Ignored:
        t16 = "ignored"
    default:
        panic("non-exhaustive match")
    }
    var t17 string = _goml_ToString_string_to_string(t16)
    _goml_runtime_core_string_println(t17)
    return struct{}{}
}

func _goml_Default_isize_default() int {
    return 0
}

func _goml_Default_string_default() string {
    return ""
}

func _goml_Debug_isize_debug(self int) string {
    var t0 string = __goml_builtin_int_to_string(self)
    return t0
}

func _goml_Debug_string_debug(self string) string {
    return self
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

func _goml_Default_PairDefaults_isize_default() _goml_PairDefaults__isize {
    var t0 int
    t0 = 0
    var t1 int
    t1 = 0
    var t2 _goml_Option__isize
    t2 = _goml_Option__isize{
        _tag: 0,
    }
    var t3 _goml_PairDefaults__isize = _goml_PairDefaults__isize{
        first: t0,
        second: t1,
        nested: t2,
    }
    return t3
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_Option_isize_is_none(self _goml_Option__isize) bool {
    var t0 bool
    switch self._tag {
    case 0:
        t0 = false
    case 1:
        t0 = true
    default:
        panic("non-exhaustive match")
    }
    var t1 bool = !t0
    return t1
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_string_to_string(self string) string {
    return self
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
