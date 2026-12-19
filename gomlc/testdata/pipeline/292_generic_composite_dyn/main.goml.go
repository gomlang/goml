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

type _goml_Sink struct {
    prefix string
}

type _goml_Ordering uint8

type dyn__Count_plus_Label_vtable struct {
    _goml_Label__label func(any) string
    _goml_Count__count func(any) int
}

type dyn__Count_plus_Label struct {
    data any
    vtable *dyn__Count_plus_Label_vtable
}

type dyn__First_of_Item_is_isize_vtable struct {
    _goml_First__value func(any) int
}

type dyn__First_of_Item_is_isize struct {
    data any
    vtable *dyn__First_of_Item_is_isize_vtable
}

type dyn__Consumer_of_string_vtable struct {
    _goml_Consumer__consume func(any, string) string
}

type dyn__Consumer_of_string struct {
    data any
    vtable *dyn__Consumer_of_string_vtable
}

type dyn__Consumer_of_isize_vtable struct {
    _goml_Consumer__consume func(any, int) string
}

type dyn__Consumer_of_isize struct {
    data any
    vtable *dyn__Consumer_of_isize_vtable
}

type dyn__Consumer_of_string_end_plus_Label_vtable struct {
    _goml_Consumer__consume func(any, string) string
    _goml_Label__label func(any) string
}

type dyn__Consumer_of_string_end_plus_Label struct {
    data any
    vtable *dyn__Consumer_of_string_end_plus_Label_vtable
}

type dyn__Child_of_string_end_plus_Root_of_string_vtable struct {
    _goml_Root__root func(any) string
    _goml_Child__child func(any) string
}

type dyn__Child_of_string_end_plus_Root_of_string struct {
    data any
    vtable *dyn__Child_of_string_end_plus_Root_of_string_vtable
}

type dyn__Family_plus_First_of_Item_is_isize_end_plus_Second_of_Item_is_string_vtable struct {
    _goml_First__value func(any) int
    _goml_Second__value func(any) string
}

type dyn__Family_plus_First_of_Item_is_isize_end_plus_Second_of_Item_is_string struct {
    data any
    vtable *dyn__Family_plus_First_of_Item_is_isize_end_plus_Second_of_Item_is_string_vtable
}

type dyn__NamedChild_plus_NamedParent_vtable struct {
    _goml_NamedChild__name func(any) string
    _goml_NamedParent__name func(any) string
}

type dyn__NamedChild_plus_NamedParent struct {
    data any
    vtable *dyn__NamedChild_plus_NamedParent_vtable
}

func dyn__Child_of_string_end_plus_Root_of_string__wrap__Sink__Root_root(self any) string {
    return _goml_Root_string_Sink_root(self.(_goml_Sink))
}

func dyn__Child_of_string_end_plus_Root_of_string__wrap__Sink__Child_child(self any) string {
    return _goml_Child_string_Sink_child(self.(_goml_Sink))
}

func dyn__Child_of_string_end_plus_Root_of_string__vtable__Sink() *dyn__Child_of_string_end_plus_Root_of_string_vtable {
    return &dyn__Child_of_string_end_plus_Root_of_string_vtable{
        _goml_Root__root: dyn__Child_of_string_end_plus_Root_of_string__wrap__Sink__Root_root,
        _goml_Child__child: dyn__Child_of_string_end_plus_Root_of_string__wrap__Sink__Child_child,
    }
}

func dyn__Consumer_of_isize__wrap__Sink__Consumer_consume(self any, p0 int) string {
    return _goml_Consumer_isize_Sink_consume(self.(_goml_Sink), p0)
}

func dyn__Consumer_of_isize__vtable__Sink() *dyn__Consumer_of_isize_vtable {
    return &dyn__Consumer_of_isize_vtable{
        _goml_Consumer__consume: dyn__Consumer_of_isize__wrap__Sink__Consumer_consume,
    }
}

func dyn__Consumer_of_string__wrap__Sink__Consumer_consume(self any, p0 string) string {
    return _goml_Consumer_string_Sink_consume(self.(_goml_Sink), p0)
}

func dyn__Consumer_of_string__vtable__Sink() *dyn__Consumer_of_string_vtable {
    return &dyn__Consumer_of_string_vtable{
        _goml_Consumer__consume: dyn__Consumer_of_string__wrap__Sink__Consumer_consume,
    }
}

func dyn__Consumer_of_string_end_plus_Label__wrap__Sink__Consumer_consume(self any, p0 string) string {
    return _goml_Consumer_string_Sink_consume(self.(_goml_Sink), p0)
}

func dyn__Consumer_of_string_end_plus_Label__wrap__Sink__Label_label(self any) string {
    return _goml_Label_Sink_label(self.(_goml_Sink))
}

func dyn__Consumer_of_string_end_plus_Label__vtable__Sink() *dyn__Consumer_of_string_end_plus_Label_vtable {
    return &dyn__Consumer_of_string_end_plus_Label_vtable{
        _goml_Consumer__consume: dyn__Consumer_of_string_end_plus_Label__wrap__Sink__Consumer_consume,
        _goml_Label__label: dyn__Consumer_of_string_end_plus_Label__wrap__Sink__Label_label,
    }
}

func dyn__Count_plus_Label__wrap__Sink__Label_label(self any) string {
    return _goml_Label_Sink_label(self.(_goml_Sink))
}

func dyn__Count_plus_Label__wrap__Sink__Count_count(self any) int {
    return _goml_Count_Sink_count(self.(_goml_Sink))
}

func dyn__Count_plus_Label__vtable__Sink() *dyn__Count_plus_Label_vtable {
    return &dyn__Count_plus_Label_vtable{
        _goml_Label__label: dyn__Count_plus_Label__wrap__Sink__Label_label,
        _goml_Count__count: dyn__Count_plus_Label__wrap__Sink__Count_count,
    }
}

func dyn__Family_plus_First_of_It_ring__wrap__Sink__First_value_h5d31da2643f10d86c192(self any) int {
    return _goml_First_Sink_value(self.(_goml_Sink))
}

func dyn__Family_plus_First_of_It_ing__wrap__Sink__Second_value_ha9bc93bf85579fac1b2c(self any) string {
    return _goml_Second_Sink_value(self.(_goml_Sink))
}

func dyn__Family_plus_First_of_It__Item_is_string__vtable__Sink_h31fb7c7a44bb205e3050() *dyn__Family_plus_First_of_Item_is_isize_end_plus_Second_of_Item_is_string_vtable {
    return &dyn__Family_plus_First_of_Item_is_isize_end_plus_Second_of_Item_is_string_vtable{
        _goml_First__value: dyn__Family_plus_First_of_It_ring__wrap__Sink__First_value_h5d31da2643f10d86c192,
        _goml_Second__value: dyn__Family_plus_First_of_It_ing__wrap__Sink__Second_value_ha9bc93bf85579fac1b2c,
    }
}

func dyn__First_of_Item_is_isize__wrap__Sink__First_value(self any) int {
    return _goml_First_Sink_value(self.(_goml_Sink))
}

func dyn__First_of_Item_is_isize__vtable__Sink() *dyn__First_of_Item_is_isize_vtable {
    return &dyn__First_of_Item_is_isize_vtable{
        _goml_First__value: dyn__First_of_Item_is_isize__wrap__Sink__First_value,
    }
}

func dyn__NamedChild_plus_NamedParent__wrap__Sink__NamedChild_name(self any) string {
    return _goml_NamedChild_Sink_name(self.(_goml_Sink))
}

func dyn__NamedChild_plus_NamedParent__wrap__Sink__NamedParent_name(self any) string {
    return _goml_NamedParent_Sink_name(self.(_goml_Sink))
}

func dyn__NamedChild_plus_NamedParent__vtable__Sink() *dyn__NamedChild_plus_NamedParent_vtable {
    return &dyn__NamedChild_plus_NamedParent_vtable{
        _goml_NamedChild__name: dyn__NamedChild_plus_NamedParent__wrap__Sink__NamedChild_name,
        _goml_NamedParent__name: dyn__NamedChild_plus_NamedParent__wrap__Sink__NamedParent_name,
    }
}

func _goml_Consumer_string_Sink_consume(self _goml_Sink, value string) string {
    var t0 string = self.prefix
    var t1 string = t0 + value
    return t1
}

func _goml_Consumer_isize_Sink_consume(self _goml_Sink, value int) string {
    var t0 string = self.prefix
    var t1 string
    var t3 string = __goml_builtin_int_to_string(value)
    t1 = t3
    var t2 string = t0 + t1
    return t2
}

func _goml_Label_Sink_label(self _goml_Sink) string {
    var t0 string = self.prefix
    return t0
}

func _goml_Count_Sink_count(self _goml_Sink) int {
    return 7
}

func _goml_Root_string_Sink_root(self _goml_Sink) string {
    var t0 string = self.prefix
    return t0
}

func _goml_Child_string_Sink_child(self _goml_Sink) string {
    return "child"
}

func _goml_First_Sink_value(self _goml_Sink) int {
    return 42
}

func _goml_Second_Sink_value(self _goml_Sink) string {
    var t0 string = self.prefix
    return t0
}

func _goml_NamedParent_Sink_name(self _goml_Sink) string {
    return "parent"
}

func _goml_NamedChild_Sink_name(self _goml_Sink) string {
    return "child"
}

func main0() struct{} {
    var t0 _goml_Sink = _goml_Sink{
        prefix: "text:",
    }
    var text dyn__Consumer_of_string = dyn__Consumer_of_string{
        data: t0,
        vtable: dyn__Consumer_of_string__vtable__Sink(),
    }
    var t1 _goml_Sink = _goml_Sink{
        prefix: "number:",
    }
    var number dyn__Consumer_of_isize = dyn__Consumer_of_isize{
        data: t1,
        vtable: dyn__Consumer_of_isize__vtable__Sink(),
    }
    var t2 string = text.vtable._goml_Consumer__consume(text.data, "ok")
    println__T_string(t2)
    var t3 string = number.vtable._goml_Consumer__consume(number.data, 42)
    println__T_string(t3)
    var t4 _goml_Sink = _goml_Sink{
        prefix: "both:",
    }
    var both dyn__Consumer_of_string_end_plus_Label = erase__T_Sink(t4)
    var t5 string = both.vtable._goml_Consumer__consume(both.data, "ok")
    var t54 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t54)
    var t6 string = both.vtable._goml_Label__label(both.data)
    var t52 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t52)
    var t7 _goml_Sink = _goml_Sink{
        prefix: "count:",
    }
    var combined dyn__Count_plus_Label = dyn__Count_plus_Label{
        data: t7,
        vtable: dyn__Count_plus_Label__vtable__Sink(),
    }
    var t8 string = combined.vtable._goml_Label__label(combined.data)
    var t50 string = _goml_ToString_string_to_string(t8)
    _goml_runtime_core_string_println(t50)
    var t9 int = combined.vtable._goml_Count__count(combined.data)
    var t48 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t48)
    var t10 dyn__Count_plus_Label
    t10 = combined
    var t11 string = t10.vtable._goml_Label__label(t10.data)
    var t46 string = _goml_ToString_string_to_string(t11)
    _goml_runtime_core_string_println(t46)
    var t12 _goml_Sink = _goml_Sink{
        prefix: "inherited",
    }
    var child dyn__Child_of_string_end_plus_Root_of_string
    var t45 dyn__Child_of_string_end_plus_Root_of_string = dyn__Child_of_string_end_plus_Root_of_string{
        data: t12,
        vtable: dyn__Child_of_string_end_plus_Root_of_string__vtable__Sink(),
    }
    child = t45
    var t13 string = child.vtable._goml_Root__root(child.data)
    var t43 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t43)
    var t14 string = child.vtable._goml_Child__child(child.data)
    var t41 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t41)
    var t15 string = child.vtable._goml_Root__root(child.data)
    var t39 string = _goml_ToString_string_to_string(t15)
    _goml_runtime_core_string_println(t39)
    var t16 string = text.vtable._goml_Consumer__consume(text.data, "ufcs")
    var t37 string = _goml_ToString_string_to_string(t16)
    _goml_runtime_core_string_println(t37)
    var t17 _goml_Sink = _goml_Sink{
        prefix: "associated",
    }
    var family dyn__Family_plus_First_of_Item_is_isize_end_plus_Second_of_Item_is_string = dyn__Family_plus_First_of_Item_is_isize_end_plus_Second_of_Item_is_string{
        data: t17,
        vtable: dyn__Family_plus_First_of_It__Item_is_string__vtable__Sink_h31fb7c7a44bb205e3050(),
    }
    var t18 int = family.vtable._goml_First__value(family.data)
    var t35 string = _goml_ToString_isize_to_string(t18)
    _goml_runtime_core_string_println(t35)
    var t19 string = family.vtable._goml_Second__value(family.data)
    var t33 string = _goml_ToString_string_to_string(t19)
    _goml_runtime_core_string_println(t33)
    var t20 _goml_Sink = _goml_Sink{
        prefix: "",
    }
    var named dyn__NamedChild_plus_NamedParent = dyn__NamedChild_plus_NamedParent{
        data: t20,
        vtable: dyn__NamedChild_plus_NamedParent__vtable__Sink(),
    }
    var t21 string = named.vtable._goml_NamedChild__name(named.data)
    var t31 string = _goml_ToString_string_to_string(t21)
    _goml_runtime_core_string_println(t31)
    var t22 string = named.vtable._goml_NamedParent__name(named.data)
    var t29 string = _goml_ToString_string_to_string(t22)
    _goml_runtime_core_string_println(t29)
    var t23 _goml_Sink = _goml_Sink{
        prefix: "",
    }
    var t24 dyn__First_of_Item_is_isize = dyn__First_of_Item_is_isize{
        data: t23,
        vtable: dyn__First_of_Item_is_isize__vtable__Sink(),
    }
    var t25 int
    var t28 int = t24.vtable._goml_First__value(t24.data)
    t25 = t28
    var t26 string = _goml_ToString_isize_to_string(t25)
    _goml_runtime_core_string_println(t26)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func erase__T_Sink(value _goml_Sink) dyn__Consumer_of_string_end_plus_Label {
    var t0 dyn__Consumer_of_string_end_plus_Label = dyn__Consumer_of_string_end_plus_Label{
        data: value,
        vtable: dyn__Consumer_of_string_end_plus_Label__vtable__Sink(),
    }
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

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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
