package main

import (
    _goml_os "os"
)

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

type _goml_vec_dyn__Display struct {
    items []dyn__Display
}

func vec_new__dyn__Display() *_goml_vec_dyn__Display {
    return &_goml_vec_dyn__Display{
        items: nil,
    }
}

func vec_push__dyn__Display(vec *_goml_vec_dyn__Display, elem dyn__Display) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_len__dyn__Display(vec *_goml_vec_dyn__Display) int {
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

type _goml_Flag struct {
    value bool
}

type _goml_Counter struct {
    cell *_goml_ref_int32
}

type closure_env_call_via_closure_f_0 struct {}

type closure_env_make_renderer_0 struct {
    tag string
}

type _goml_Ordering uint8

type dyn__Display_vtable struct {
    show func(any) string
    show_with func(any, string, string) string
    tick func(any) struct{}
    bump func(any, int32) int32
}

type dyn__Display struct {
    data any
    vtable *dyn__Display_vtable
}

func dyn__Display__wrap__Counter__show(self any) string {
    return _goml_Display_Counter_show(self.(_goml_Counter))
}

func dyn__Display__wrap__Counter__show_with(self any, p0 string, p1 string) string {
    return _goml_Display_Counter_show_with(self.(_goml_Counter), p0, p1)
}

func dyn__Display__wrap__Counter__tick(self any) struct{} {
    return _goml_Display_Counter_tick(self.(_goml_Counter))
}

func dyn__Display__wrap__Counter__bump(self any, p0 int32) int32 {
    return _goml_Display_Counter_bump(self.(_goml_Counter), p0)
}

func dyn__Display__vtable__Counter() *dyn__Display_vtable {
    return &dyn__Display_vtable{
        show: dyn__Display__wrap__Counter__show,
        show_with: dyn__Display__wrap__Counter__show_with,
        tick: dyn__Display__wrap__Counter__tick,
        bump: dyn__Display__wrap__Counter__bump,
    }
}

func dyn__Display__wrap__Flag__show(self any) string {
    return _goml_Display_Flag_show(self.(_goml_Flag))
}

func dyn__Display__wrap__Flag__show_with(self any, p0 string, p1 string) string {
    return _goml_Display_Flag_show_with(self.(_goml_Flag), p0, p1)
}

func dyn__Display__wrap__Flag__tick(self any) struct{} {
    return _goml_Display_Flag_tick(self.(_goml_Flag))
}

func dyn__Display__wrap__Flag__bump(self any, p0 int32) int32 {
    return _goml_Display_Flag_bump(self.(_goml_Flag), p0)
}

func dyn__Display__vtable__Flag() *dyn__Display_vtable {
    return &dyn__Display_vtable{
        show: dyn__Display__wrap__Flag__show,
        show_with: dyn__Display__wrap__Flag__show_with,
        tick: dyn__Display__wrap__Flag__tick,
        bump: dyn__Display__wrap__Flag__bump,
    }
}

func dyn__Display__wrap__Point__show(self any) string {
    return _goml_Display_Point_show(self.(_goml_Point))
}

func dyn__Display__wrap__Point__show_with(self any, p0 string, p1 string) string {
    return _goml_Display_Point_show_with(self.(_goml_Point), p0, p1)
}

func dyn__Display__wrap__Point__tick(self any) struct{} {
    return _goml_Display_Point_tick(self.(_goml_Point))
}

func dyn__Display__wrap__Point__bump(self any, p0 int32) int32 {
    return _goml_Display_Point_bump(self.(_goml_Point), p0)
}

func dyn__Display__vtable__Point() *dyn__Display_vtable {
    return &dyn__Display_vtable{
        show: dyn__Display__wrap__Point__show,
        show_with: dyn__Display__wrap__Point__show_with,
        tick: dyn__Display__wrap__Point__tick,
        bump: dyn__Display__wrap__Point__bump,
    }
}

func _goml_Display_Point_show(self _goml_Point) string {
    var t0 int32 = self.x
    var t1 string
    var t9 string = __goml_builtin_int32_to_string(t0)
    t1 = t9
    var t2 string = "Point(" + t1
    var t3 string = t2 + ","
    var t4 int32 = self.y
    var t5 string
    var t8 string = __goml_builtin_int32_to_string(t4)
    t5 = t8
    var t6 string = t3 + t5
    var t7 string = t6 + ")"
    return t7
}

func _goml_Display_Point_show_with(self _goml_Point, prefix string, suffix string) string {
    var t0 string = prefix + "Point("
    var t1 int32 = self.x
    var t2 string
    var t11 string = __goml_builtin_int32_to_string(t1)
    t2 = t11
    var t3 string = t0 + t2
    var t4 string = t3 + ","
    var t5 int32 = self.y
    var t6 string
    var t10 string = __goml_builtin_int32_to_string(t5)
    t6 = t10
    var t7 string = t4 + t6
    var t8 string = t7 + ")"
    var t9 string = t8 + suffix
    return t9
}

func _goml_Display_Point_tick(self _goml_Point) struct{} {
    return struct{}{}
}

func _goml_Display_Point_bump(self _goml_Point, delta int32) int32 {
    var t0 int32 = self.x
    var t1 int32 = self.y
    var t2 int32 = t0 + t1
    var t3 int32 = t2 + delta
    return t3
}

func _goml_Display_Flag_show(self _goml_Flag) string {
    var t0 bool = self.value
    if t0 {
        return "Flag(true)"
    } else {
        return "Flag(false)"
    }
}

func _goml_Display_Flag_show_with(self _goml_Flag, prefix string, suffix string) string {
    var t0 bool = self.value
    if t0 {
        var t1 string = prefix + "Flag(true)"
        var t2 string = t1 + suffix
        return t2
    } else {
        var t3 string = prefix + "Flag(false)"
        var t4 string = t3 + suffix
        return t4
    }
}

func _goml_Display_Flag_tick(self _goml_Flag) struct{} {
    return struct{}{}
}

func _goml_Display_Flag_bump(self _goml_Flag, delta int32) int32 {
    var t0 bool = self.value
    if t0 {
        return delta
    } else {
        var t1 int32 = -delta
        return t1
    }
}

func _goml_Display_Counter_show(self _goml_Counter) string {
    var t0 *_goml_ref_int32 = self.cell
    var t1 int32
    var t6 int32 = ref_get__int32(t0)
    t1 = t6
    var t2 string
    var t5 string = __goml_builtin_int32_to_string(t1)
    t2 = t5
    var t3 string = "Counter(" + t2
    var t4 string = t3 + ")"
    return t4
}

func _goml_Display_Counter_show_with(self _goml_Counter, prefix string, suffix string) string {
    var t0 string = prefix + "Counter("
    var t1 *_goml_ref_int32 = self.cell
    var t2 int32
    var t8 int32 = ref_get__int32(t1)
    t2 = t8
    var t3 string
    var t7 string = __goml_builtin_int32_to_string(t2)
    t3 = t7
    var t4 string = t0 + t3
    var t5 string = t4 + ")"
    var t6 string = t5 + suffix
    return t6
}

func _goml_Display_Counter_tick(self _goml_Counter) struct{} {
    var t0 *_goml_ref_int32 = self.cell
    var t1 int32
    var t4 int32 = ref_get__int32(t0)
    t1 = t4
    var next int32 = t1 + 1
    var t2 *_goml_ref_int32 = self.cell
    ref_set__int32(t2, next)
    return struct{}{}
}

func _goml_Display_Counter_bump(self _goml_Counter, delta int32) int32 {
    var t0 *_goml_ref_int32 = self.cell
    var t1 int32
    var t4 int32 = ref_get__int32(t0)
    t1 = t4
    var next int32 = t1 + delta
    var t2 *_goml_ref_int32 = self.cell
    ref_set__int32(t2, next)
    return next
}

func show_dyn(x dyn__Display) string {
    var t0 string = x.vtable.show_with(x.data, "<", ">")
    return t0
}

func call_via_closure(x dyn__Display, tag string) string {
    var t0 closure_env_call_via_closure_f_0 = closure_env_call_via_closure_f_0{}
    var f func(dyn__Display, string) string = func(p0 dyn__Display, p1 string) string {
        return closure_call_via_closure_f_0_apply(t0, p0, p1)
    }
    var t1 string = f(x, tag)
    return t1
}

func make_renderer(tag string) func(dyn__Display) string {
    var t0 closure_env_make_renderer_0 = closure_env_make_renderer_0{
        tag: tag,
    }
    var t1 func(dyn__Display) string = func(p0 dyn__Display) string {
        return closure_make_renderer_0_apply(t0, p0)
    }
    return t1
}

func main0() struct{} {
    var p1_ _goml_Point = _goml_Point{
        x: 1,
        y: 2,
    }
    var p2_ _goml_Point = _goml_Point{
        x: 3,
        y: 4,
    }
    var f1 _goml_Flag = _goml_Flag{
        value: true,
    }
    var f2 _goml_Flag = _goml_Flag{
        value: false,
    }
    var t0 *_goml_ref_int32 = _goml_Ref_i32_new(10)
    var c _goml_Counter = _goml_Counter{
        cell: t0,
    }
    var dp1 dyn__Display = dyn__Display{
        data: p1_,
        vtable: dyn__Display__vtable__Point(),
    }
    var dp2 dyn__Display = dyn__Display{
        data: p2_,
        vtable: dyn__Display__vtable__Point(),
    }
    var df1 dyn__Display = dyn__Display{
        data: f1,
        vtable: dyn__Display__vtable__Flag(),
    }
    var df2 dyn__Display = dyn__Display{
        data: f2,
        vtable: dyn__Display__vtable__Flag(),
    }
    var dc dyn__Display = dyn__Display{
        data: c,
        vtable: dyn__Display__vtable__Counter(),
    }
    var render_star func(dyn__Display) string = make_renderer("*")
    var render_angle func(dyn__Display) string = make_renderer("<")
    var s0 string = show_dyn(dp2)
    var s1 string = call_via_closure(df2, "*")
    var t1 string = render_star(dp1)
    var t2 string = t1 + "|"
    var t3 string = render_angle(df1)
    var s2 string = t2 + t3
    var v *_goml_vec_dyn__Display
    var t45 *_goml_vec_dyn__Display = vec_new__dyn__Display()
    v = t45
    vec_push__dyn__Display(v, dp1)
    vec_push__dyn__Display(v, df1)
    vec_push__dyn__Display(v, dc)
    var vlen int
    var t41 int = vec_len__dyn__Display(v)
    vlen = t41
    var t4 int32
    switch vlen {
    case 2:
        t4 = 3
    default:
        t4 = 5
    }
    var t39 string = _goml_ToString_string_to_string(s0)
    _goml_runtime_core_string_println(t39)
    var t37 string = _goml_ToString_string_to_string(s1)
    _goml_runtime_core_string_println(t37)
    var t35 string = _goml_ToString_string_to_string(s2)
    _goml_runtime_core_string_println(t35)
    var i *_goml_ref_int32
    var value int32 = 0
    var t34 *_goml_ref_int32 = ref__int32(value)
    i = t34
    Loop_loop0:
    for {
        var t19 int32
        var t33 int32 = ref_get__int32(i)
        t19 = t33
        var t20 bool = t19 < 3
        if t20 {
            var line string
            dc.vtable.tick(dc.data)
            var t28 string = dc.vtable.show_with(dc.data, "[", "]")
            var t29 string = t28 + ":"
            var t30 int32 = dc.vtable.bump(dc.data, t4)
            var t31 string = i32_to_string(t30)
            var t32 string = t29 + t31
            line = t32
            var t25 string = _goml_ToString_string_to_string(line)
            _goml_runtime_core_string_println(t25)
            var t21 int32
            var t24 int32 = ref_get__int32(i)
            t21 = t24
            var t22 int32 = t21 + 1
            ref_set__int32(i, t22)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t8 string
    var t18 string = __goml_builtin_int_to_string(vlen)
    t8 = t18
    var t9 string = "len:" + t8
    var t16 string = _goml_ToString_string_to_string(t9)
    _goml_runtime_core_string_println(t16)
    var t11 string
    var t15 string = __goml_builtin_int32_to_string(t4)
    t11 = t15
    var t12 string = "delta:" + t11
    var t13 string = _goml_ToString_string_to_string(t12)
    _goml_runtime_core_string_println(t13)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_Ref_i32_new(value int32) *_goml_ref_int32 {
    var t0 *_goml_ref_int32 = ref__int32(value)
    return t0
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

func closure_call_via_closure_f_0_apply(env closure_env_call_via_closure_f_0, v dyn__Display, t string) string {
    var t0 string = v.vtable.show_with(v.data, t, t)
    return t0
}

func closure_make_renderer_0_apply(env closure_env_make_renderer_0, x dyn__Display) string {
    var tag string = env.tag
    var t0 string = x.vtable.show_with(x.data, tag, tag)
    return t0
}

func main() {
    main0()
}
