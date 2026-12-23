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

type _goml_Tuple4_string_string_int_int struct {
    _0 string
    _1 string
    _2 int
    _3 int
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

type _pkg_std__location__Location struct {
    module string
    file string
    line int
    column int
}

type _goml_Probe struct {
    name string
}

type _goml_Holder__isize struct {
    value int
}

type _goml_Holder__string struct {
    value string
}

type closure_env_through_closure_run_0 struct {
    _goml_m__i_caller _goml_Tuple4_string_string_int_int
}

type closure_env_main_0 struct {}

type closure_env_main_1 struct {}

type closure_env_make_0 struct {}

type closure_env_deferred_0 struct {}

type _goml_Ordering uint8

func here(_goml_m__i_caller _goml_Tuple4_string_string_int_int) string {
    var t0 _pkg_std__location__Location
    var t10 string = _goml_m__i_caller._0
    var t11 string = _goml_m__i_caller._1
    var t12 int = _goml_m__i_caller._2
    var t13 int = _goml_m__i_caller._3
    var t14 _pkg_std__location__Location = _pkg_std__location__Location{
        module: t10,
        file: t11,
        line: t12,
        column: t13,
    }
    t0 = t14
    var t1 string = t0.file
    var t2 string = t1 + ":"
    var t3 int = t0.line
    var t4 string = isize_to_string(t3)
    var t6 string = t2 + t4 + ":"
    var t7 int = t0.column
    var t8 string = isize_to_string(t7)
    return t6 + t8
}

func outer(label string, _goml_m__i_caller _goml_Tuple4_string_string_int_int) string {
    var t0 string = label + " "
    var t1 string
    var t3 _pkg_std__location__Location = std_location_current(_goml_m__i_caller)
    t1 = _goml_ToString_std_location_Location_to_string(t3)
    return t0 + t1
}

func untracked() string {
    var t0 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 14,
        _3: 5,
    }
    var t1 _pkg_std__location__Location = std_location_current(t0)
    return _goml_ToString_std_location_Location_to_string(t1)
}

func _goml_Probe_new(name string, _goml_m__i_caller _goml_Tuple4_string_string_int_int) _goml_Probe {
    var t0 string = name + "@"
    var t1 string
    var t4 _pkg_std__location__Location = std_location_current(_goml_m__i_caller)
    t1 = _goml_ToString_std_location_Location_to_string(t4)
    var t2 string = t0 + t1
    return _goml_Probe{
        name: t2,
    }
}

func _goml_Probe_at(self _goml_Probe, _goml_m__i_caller _goml_Tuple4_string_string_int_int) string {
    var t0 string = self.name
    var t1 string = t0 + " "
    var t2 string
    var t4 _pkg_std__location__Location = std_location_current(_goml_m__i_caller)
    t2 = _goml_ToString_std_location_Location_to_string(t4)
    return t1 + t2
}

func _goml_Probe_chain(self _goml_Probe) _goml_Probe {
    return self
}

func _goml_Holder_isize_tag(self _goml_Holder__isize, _goml_m__i_caller _goml_Tuple4_string_string_int_int) string {
    var t0 string
    var t2 _pkg_std__location__Location = std_location_current(_goml_m__i_caller)
    t0 = _goml_ToString_std_location_Location_to_string(t2)
    return "number " + t0
}

func through_closure(_goml_m__i_caller _goml_Tuple4_string_string_int_int) string {
    var t0 closure_env_through_closure_run_0 = closure_env_through_closure_run_0{
        _goml_m__i_caller: _goml_m__i_caller,
    }
    var run func() string = func() string {
        return closure_through_closure_run_0_apply(t0)
    }
    return run()
}

func main0() struct{} {
    var t0 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 76,
        _3: 13,
    }
    var t1 string = here(t0)
    println__T_string(t1)
    var t2 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 77,
        _3: 13,
    }
    var t3 string = outer("outer", t2)
    println__T_string(t3)
    var t4 string = untracked()
    println__T_string(t4)
    var t5 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 79,
        _3: 20,
    }
    var t6 string = here(t5)
    var t7 string = "中文" + t6
    println__T_string(t7)
    var t8 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 80,
        _3: 13,
    }
    var t9 _goml_Probe = _goml_Probe_new("static", t8)
    var t10 string = t9.name
    println__T_string(t10)
    var t11 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 82,
        _3: 9,
    }
    var t12 _goml_Probe = _goml_Probe_new("chain", t11)
    var t13 _goml_Probe = _goml_Probe_chain(t12)
    var t14 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 84,
        _3: 14,
    }
    var t15 string = _goml_Probe_at(t13, t14)
    println__T_string(t15)
    var t16 _goml_Holder__isize = _goml_Holder__isize{
        value: 1,
    }
    var t17 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 86,
        _3: 33,
    }
    var t18 string = _goml_Holder_isize_tag(t16, t17)
    println__T_string(t18)
    var t19 string = "untracked text"
    println__T_string(t19)
    var t20 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 88,
        _3: 13,
    }
    var t21 string = generic__T_isize(1, t20)
    var t22 string = t21 + " "
    var t23 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 88,
        _3: 32,
    }
    var t24 string = generic__T_string("x", t23)
    var t25 string = t22 + t24
    println__T_string(t25)
    var t26 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 89,
        _3: 13,
    }
    var t27 string = through_closure(t26)
    var t74 string = _goml_ToString_string_to_string(t27)
    _goml_runtime_core_string_println(t74)
    var t28 closure_env_main_0 = closure_env_main_0{}
    var t29 func() string = func() string {
        return closure_main_0_apply(t28)
    }
    var t30 string = t29()
    var t71 string = _goml_ToString_string_to_string(t30)
    _goml_runtime_core_string_println(t71)
    var t31 closure_env_main_1 = closure_env_main_1{}
    var t32 func() string = func() string {
        return closure_main_1_apply(t31)
    }
    var t33 string = t32()
    var t68 string = _goml_ToString_string_to_string(t33)
    _goml_runtime_core_string_println(t68)
    var t34 closure_env_make_0 = closure_env_make_0{}
    var make_ func(string) _goml_Probe = func(p0 string) _goml_Probe {
        return closure_make_0_apply(t34, p0)
    }
    var t35 _goml_Probe = make_("made")
    var t36 string = t35.name
    var t66 string = _goml_ToString_string_to_string(t36)
    _goml_runtime_core_string_println(t66)
    var t37 closure_env_deferred_0 = closure_env_deferred_0{}
    var deferred func(_goml_Probe) string = func(p0 _goml_Probe) string {
        return closure_deferred_0_apply(t37, p0)
    }
    var t38 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 95,
        _3: 22,
    }
    var t39 _goml_Probe
    var name string = "deferred"
    var t62 string = name + "@"
    var t63 string = here(t38)
    var t64 string = t62 + t63
    var t65 _goml_Probe = _goml_Probe{
        name: t64,
    }
    t39 = t65
    var t40 string = deferred(t39)
    var t60 string = _goml_ToString_string_to_string(t40)
    _goml_runtime_core_string_println(t60)
    var t41 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 96,
        _3: 16,
    }
    var t42 string
    var t58 _pkg_std__location__Location = std_location_current(t41)
    t42 = _goml_ToString_std_location_Location_to_string(t58)
    var t43 string = t42
    var t56 string = _goml_ToString_string_to_string(t43)
    _goml_runtime_core_string_println(t56)
    var value int = 42
    var t54 string = _goml_ToString_isize_to_string(value)
    _goml_runtime_core_string_println(t54)
    var t49 string = ""
    var t50 string = "main.goml"
    var t51 int = 98
    var t52 int = 13
    var t53 _pkg_std__location__Location = _pkg_std__location__Location{
        module: t49,
        file: t50,
        line: t51,
        column: t52,
    }
    var t45 string = t53.module
    var t46 bool = t45 == ""
    var t47 string = _goml_ToString_bool_to_string(t46)
    _goml_runtime_core_string_println(t47)
    return struct{}{}
}

func std_location_current(_goml_m__i_caller _goml_Tuple4_string_string_int_int) _pkg_std__location__Location {
    var t0 string = _goml_m__i_caller._0
    var t1 string = _goml_m__i_caller._1
    var t2 int = _goml_m__i_caller._2
    var t3 int = _goml_m__i_caller._3
    return _pkg_std__location__Location{
        module: t0,
        file: t1,
        line: t2,
        column: t3,
    }
}

func _goml_ToString_std_location_Location_to_string(self _pkg_std__location__Location) string {
    var t0 string = self.file
    var t1 string = t0 + ":"
    var t2 int = self.line
    var t3 string = __goml_builtin_int_to_string(t2)
    var t5 string = t1 + t3 + ":"
    var t6 int = self.column
    var t7 string = __goml_builtin_int_to_string(t6)
    return t5 + t7
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func generic__T_isize(value int, _goml_m__i_caller _goml_Tuple4_string_string_int_int) string {
    var t0 string = __goml_builtin_int_to_string(value)
    var t1 string = t0 + " "
    var t2 string
    var t4 _pkg_std__location__Location = std_location_current(_goml_m__i_caller)
    t2 = _goml_ToString_std_location_Location_to_string(t4)
    return t1 + t2
}

func generic__T_string(value string, _goml_m__i_caller _goml_Tuple4_string_string_int_int) string {
    var t0 string = value
    var t1 string = t0 + " "
    var t2 string
    var t4 _pkg_std__location__Location = std_location_current(_goml_m__i_caller)
    t2 = _goml_ToString_std_location_Location_to_string(t4)
    return t1 + t2
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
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

func closure_through_closure_run_0_apply(env closure_env_through_closure_run_0) string {
    var _goml_m__i_caller _goml_Tuple4_string_string_int_int = env._goml_m__i_caller
    var t0 _pkg_std__location__Location = std_location_current(_goml_m__i_caller)
    return _goml_ToString_std_location_Location_to_string(t0)
}

func closure_main_0_apply(env closure_env_main_0) string {
    var t0 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 90,
        _3: 19,
    }
    var t1 _pkg_std__location__Location = std_location_current(t0)
    return _goml_ToString_std_location_Location_to_string(t1)
}

func closure_main_1_apply(env closure_env_main_1) string {
    var t0 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 91,
        _3: 22,
    }
    var t1 _pkg_std__location__Location = std_location_current(t0)
    return _goml_ToString_std_location_Location_to_string(t1)
}

func closure_make_0_apply(env closure_env_make_0, _goml_m__i_method__value22__ string) _goml_Probe {
    var t0 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 92,
        _3: 35,
    }
    var t1 string = _goml_m__i_method__value22__ + "@"
    var t2 string = here(t0)
    var t3 string = t1 + t2
    return _goml_Probe{
        name: t3,
    }
}

func closure_deferred_0_apply(env closure_env_deferred_0, probe _goml_Probe) string {
    var t0 _goml_Tuple4_string_string_int_int = _goml_Tuple4_string_string_int_int{
        _0: "",
        _1: "main.goml",
        _2: 94,
        _3: 34,
    }
    var t1 string = probe.name
    var t2 string = t1 + " "
    var t3 string = here(t0)
    return t2 + t3
}

func main() {
    main0()
}
