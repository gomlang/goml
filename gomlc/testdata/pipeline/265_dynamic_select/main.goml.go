package main

import (
    _goml_os "os"
    _goml_reflect "reflect"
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

type _goml_vec__pkg_std__channel__Operation___isize struct {
    items []_pkg_std__channel__Operation___isize
}

func vec_new___pkg_std__channel__Operation___isize() *_goml_vec__pkg_std__channel__Operation___isize {
    return &_goml_vec__pkg_std__channel__Operation___isize{
        items: nil,
    }
}

func vec_len___pkg_std__channel__Operation___isize(vec *_goml_vec__pkg_std__channel__Operation___isize) int {
    return int(len(vec.items))
}

type _goml_vec_int struct {
    items []int
}

func vec_new__int() *_goml_vec_int {
    return &_goml_vec_int{
        items: nil,
    }
}

func vec_with_capacity__int(capacity int) *_goml_vec_int {
    return &_goml_vec_int{
        items: make([]int, 0, capacity),
    }
}

func vec_push__int(vec *_goml_vec_int, elem int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_len__int(vec *_goml_vec_int) int {
    return int(len(vec.items))
}

type _goml_vec_Receiver_int struct {
    items []<-chan int
}

func vec_new__Receiver_int() *_goml_vec_Receiver_int {
    return &_goml_vec_Receiver_int{
        items: nil,
    }
}

func vec_push__Receiver_int(vec *_goml_vec_Receiver_int, elem <-chan int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_len__Receiver_int(vec *_goml_vec_Receiver_int) int {
    return int(len(vec.items))
}

type _goml_vec_Sender_int struct {
    items []chan<- int
}

func vec_new__Sender_int() *_goml_vec_Sender_int {
    return &_goml_vec_Sender_int{
        items: nil,
    }
}

func vec_push__Sender_int(vec *_goml_vec_Sender_int, elem chan<- int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_len__Sender_int(vec *_goml_vec_Sender_int) int {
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

type _goml_Tuple4_9Slice_int_18Slice_Receiver_int_16Slice_Sender_int_Slice_int struct {
    _0 []int
    _1 []<-chan int
    _2 []chan<- int
    _3 []int
}

type _goml_Tuple5_int_int_int_bool_bool struct {
    _0 int
    _1 int
    _2 int
    _3 bool
    _4 bool
}

type _goml_Tuple2_int_bool struct {
    _0 int
    _1 bool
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

type _pkg_std__channel__PreparedOperations___isize struct {
    kinds *_goml_vec_int
    receivers *_goml_vec_Receiver_int
    senders *_goml_vec_Sender_int
    values *_goml_vec_int
}

type _goml_Ordering uint8

type _pkg_std__channel__SelectError struct {
    _p0 int
    _p1 int
    _tag uint8
}

type _pkg_std__channel__Selection___isize interface {
    is_pkg_std__channel__Selection___isize()
}

type _goml_Received struct {
    _0 int
    _1 _goml_Option__isize
}

func (_ _goml_Received) is_pkg_std__channel__Selection___isize() {}

type _goml_Sent struct {
    _0 int
}

func (_ _goml_Sent) is_pkg_std__channel__Selection___isize() {}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _pkg_std__channel__Operation___isize interface {
    is_pkg_std__channel__Operation___isize()
}

type _goml_Receive struct {
    _0 <-chan int
}

func (_ _goml_Receive) is_pkg_std__channel__Operation___isize() {}

type _goml_Send struct {
    _0 chan<- int
    _1 int
}

func (_ _goml_Send) is_pkg_std__channel__Operation___isize() {}

type _pkg_Option___std__channel__Selection___isize struct {
    _p0 _pkg_std__channel__Selection___isize
    _tag uint8
}

type _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f interface {
    is_pkg_Result___Option___std_e___std__channel__SelectError_h3492ad8109f2b69d3ad8()
}

type _pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94 struct {
    _0 _pkg_Option___std__channel__Selection___isize
}

func (_ _pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94) is_pkg_Result___Option___std_e___std__channel__SelectError_h3492ad8109f2b69d3ad8() {}

type _pkg_Result___Option___std___std__channel__SelectError_Err_h522303808b3c43c6acd9 struct {
    _0 _pkg_std__channel__SelectError
}

func (_ _pkg_Result___Option___std___std__channel__SelectError_Err_h522303808b3c43c6acd9) is_pkg_Result___Option___std_e___std__channel__SelectError_h3492ad8109f2b69d3ad8() {}

type _pkg_Result___std__channel__Selection___isize___std__channel__SelectError struct {
    _p1 _pkg_std__channel__SelectError
    _p0 _pkg_std__channel__Selection___isize
    _tag uint8
}

const (
    _pkg_std__channel__MAX_SELECT_CASES int = 65536
)

func print_selection(value _pkg_std__channel__Selection___isize) struct{} {
    switch value.(type) {
    case _goml_Received:
        var t0 int = value.(_goml_Received)._0
        var t1 _goml_Option__isize = value.(_goml_Received)._1
        var t6 string = _goml_ToString_isize_to_string(t0)
        _goml_runtime_core_string_println(t6)
        var t2 int
        var fallback int = -1
        switch t1._tag {
        case 0:
            t2 = fallback
        case 1:
            var t5 int = t1._p0
            t2 = t5
        default:
            panic("non-exhaustive match")
        }
        var t3 string = _goml_ToString_isize_to_string(t2)
        _goml_runtime_core_string_println(t3)
        return struct{}{}
    case _goml_Sent:
        var t8 int = value.(_goml_Sent)._0
        var t9 string = _goml_ToString_isize_to_string(t8)
        _goml_runtime_core_string_println(t9)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var first chan int = _goml_Channel_isize_new(1)
    var second chan int = _goml_Channel_isize_new(1)
    _goml_Channel_isize_send(first, 10)
    _goml_Channel_isize_send(second, 20)
    var t0 <-chan int = _goml_Channel_isize_receiver(first)
    var t1 _pkg_std__channel__Operation___isize = _goml_Receive{
        _0: t0,
    }
    var t2 <-chan int = _goml_Channel_isize_receiver(second)
    var t3 _pkg_std__channel__Operation___isize = _goml_Receive{
        _0: t2,
    }
    var t4 [2]_pkg_std__channel__Operation___isize = [2]_pkg_std__channel__Operation___isize{t1, t3}
    var operations *_goml_vec__pkg_std__channel__Operation___isize = func(values [2]_pkg_std__channel__Operation___isize) *_goml_vec__pkg_std__channel__Operation___isize {
        var storage struct {
            vector _goml_vec__pkg_std__channel__Operation___isize
            values [2]_pkg_std__channel__Operation___isize
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t4)
    var t5 int = _goml_Vec_std_channel_Operation_isize_len(operations)
    var t6 []_pkg_std__channel__Operation___isize = func(p0 *_goml_vec__pkg_std__channel__Operation___isize, p1 int, p2 int) []_pkg_std__channel__Operation___isize {
        var view []_pkg_std__channel__Operation___isize = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(operations, 0, t5)
    var t7 _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f = std_channel_try_select_priority_T_isize(t6)
    switch t7.(type) {
    case _pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94:
        var t55 _pkg_Option___std__channel__Selection___isize = t7.(_pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94)._0
        switch t55._tag {
        case 1:
            var t56 _pkg_std__channel__Selection___isize = t55._p0
            switch t56.(type) {
            case _goml_Received:
                var t57 int = t56.(_goml_Received)._0
                var t58 _goml_Option__isize = t56.(_goml_Received)._1
                println__T_isize(t57)
                var t60 int = _goml_Option_isize_unwrap_or(t58, -1)
                println__T_isize(t60)
            case _goml_Sent:
                var t62 int = t56.(_goml_Sent)._0
                println__T_isize(t62)
            default:
                panic("non-exhaustive match")
            }
        default:
            var value_3 int = -1
            var t64 string = _goml_ToString_isize_to_string(value_3)
            _goml_runtime_core_string_println(t64)
        }
    default:
        var value_4 int = -1
        var t66 string = _goml_ToString_isize_to_string(value_4)
        _goml_runtime_core_string_println(t66)
    }
    var t8 int = _goml_Vec_std_channel_Operation_isize_len(operations)
    var t9 []_pkg_std__channel__Operation___isize = func(p0 *_goml_vec__pkg_std__channel__Operation___isize, p1 int, p2 int) []_pkg_std__channel__Operation___isize {
        var view []_pkg_std__channel__Operation___isize = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(operations, 0, t8)
    var t10 _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f = std_channel_try_select_T_isize(t9)
    switch t10.(type) {
    case _pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94:
        var t42 _pkg_Option___std__channel__Selection___isize = t10.(_pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94)._0
        switch t42._tag {
        case 1:
            var t43 _pkg_std__channel__Selection___isize = t42._p0
            switch t43.(type) {
            case _goml_Received:
                var t44 int = t43.(_goml_Received)._0
                var t45 _goml_Option__isize = t43.(_goml_Received)._1
                println__T_isize(t44)
                var t47 int = _goml_Option_isize_unwrap_or(t45, -1)
                println__T_isize(t47)
            case _goml_Sent:
                var t49 int = t43.(_goml_Sent)._0
                println__T_isize(t49)
            default:
                panic("non-exhaustive match")
            }
        default:
            var value_1 int = -2
            var t51 string = _goml_ToString_isize_to_string(value_1)
            _goml_runtime_core_string_println(t51)
        }
    default:
        var value_2 int = -2
        var t53 string = _goml_ToString_isize_to_string(value_2)
        _goml_runtime_core_string_println(t53)
    }
    var empty chan int = _goml_Channel_isize_new(0)
    var target chan int = _goml_Channel_isize_new(1)
    var t11 <-chan int = _goml_Channel_isize_receiver(empty)
    var t12 _pkg_std__channel__Operation___isize = _goml_Receive{
        _0: t11,
    }
    var t13 chan<- int = _goml_Channel_isize_sender(target)
    var t14 _pkg_std__channel__Operation___isize = _goml_Send{
        _0: t13,
        _1: 30,
    }
    var t15 [2]_pkg_std__channel__Operation___isize = [2]_pkg_std__channel__Operation___isize{t12, t14}
    var mixed *_goml_vec__pkg_std__channel__Operation___isize = func(values [2]_pkg_std__channel__Operation___isize) *_goml_vec__pkg_std__channel__Operation___isize {
        var storage struct {
            vector _goml_vec__pkg_std__channel__Operation___isize
            values [2]_pkg_std__channel__Operation___isize
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t15)
    var t16 int = _goml_Vec_std_channel_Operation_isize_len(mixed)
    var t17 []_pkg_std__channel__Operation___isize = func(p0 *_goml_vec__pkg_std__channel__Operation___isize, p1 int, p2 int) []_pkg_std__channel__Operation___isize {
        var view []_pkg_std__channel__Operation___isize = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(mixed, 0, t16)
    var t18 _pkg_Result___std__channel__Selection___isize___std__channel__SelectError = std_channel_select_T_isize(t17)
    switch t18._tag {
    case 0:
        var t38 _pkg_std__channel__Selection___isize = t18._p0
        print_selection(t38)
    case 1:
        var value int = -3
        var t40 string = _goml_ToString_isize_to_string(value)
        _goml_runtime_core_string_println(t40)
    default:
        panic("non-exhaustive match")
    }
    var t19 _goml_Option__isize = _goml_Channel_isize_recv(target)
    var t20 int = _goml_Option_isize_unwrap_or(t19, -4)
    println__T_isize(t20)
    var t21 <-chan int = _goml_Channel_isize_receiver(empty)
    var t22 _pkg_std__channel__Operation___isize = _goml_Receive{
        _0: t21,
    }
    var t23 [1]_pkg_std__channel__Operation___isize = [1]_pkg_std__channel__Operation___isize{t22}
    var none *_goml_vec__pkg_std__channel__Operation___isize = func(values [1]_pkg_std__channel__Operation___isize) *_goml_vec__pkg_std__channel__Operation___isize {
        var storage struct {
            vector _goml_vec__pkg_std__channel__Operation___isize
            values [1]_pkg_std__channel__Operation___isize
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t23)
    var t24 int = _goml_Vec_std_channel_Operation_isize_len(none)
    var t25 []_pkg_std__channel__Operation___isize = func(p0 *_goml_vec__pkg_std__channel__Operation___isize, p1 int, p2 int) []_pkg_std__channel__Operation___isize {
        var view []_pkg_std__channel__Operation___isize = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(none, 0, t24)
    var t26 _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f = std_channel_try_select_T_isize(t25)
    var t27 int
    switch t26.(type) {
    case _pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94:
        var t37 _pkg_Option___std__channel__Selection___isize = t26.(_pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94)._0
        switch t37._tag {
        case 0:
            t27 = 40
        default:
            t27 = -5
        }
    default:
        t27 = -5
    }
    println__T_isize(t27)
    var no_operations *_goml_vec__pkg_std__channel__Operation___isize
    var t36 *_goml_vec__pkg_std__channel__Operation___isize = vec_new___pkg_std__channel__Operation___isize()
    no_operations = t36
    var t28 int
    var t35 int = vec_len___pkg_std__channel__Operation___isize(no_operations)
    t28 = t35
    var t29 []_pkg_std__channel__Operation___isize = func(p0 *_goml_vec__pkg_std__channel__Operation___isize, p1 int, p2 int) []_pkg_std__channel__Operation___isize {
        var view []_pkg_std__channel__Operation___isize = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(no_operations, 0, t28)
    var t30 _pkg_Result___std__channel__Selection___isize___std__channel__SelectError = std_channel_select_T_isize(t29)
    var t31 int
    switch t30._tag {
    case 1:
        var t34 _pkg_std__channel__SelectError = t30._p1
        switch t34._tag {
        case 0:
            t31 = 50
        default:
            t31 = -6
        }
    default:
        t31 = -6
    }
    var t32 string = _goml_ToString_isize_to_string(t31)
    _goml_runtime_core_string_println(t32)
    return struct{}{}
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Option_isize_unwrap_or(self _goml_Option__isize, fallback int) int {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        var t0 int = self._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Channel_isize_new(capacity int) chan int {
    var t0 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    return t0
}

func _goml_Channel_isize_send(self chan int, value int) struct{} {
    func(p0 chan int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(self, value)
    return struct{}{}
}

func _goml_Channel_isize_receiver(self chan int) <-chan int {
    var t0 <-chan int = func(p0 chan int) <-chan int {
        return p0
    }(self)
    return t0
}

func std_channel_try_select_priority_T_isize(operations []_pkg_std__channel__Operation___isize) _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f {
    var t0 int
    var t23 int = len(operations)
    t0 = t23
    var t1 bool = t0 == 0
    if t1 {
        var t2 _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f = _pkg_Result___Option___std___std__channel__SelectError_Err_h522303808b3c43c6acd9{
            _0: _pkg_std__channel__SelectError{
                _tag: 0,
            },
        }
        return t2
    } else {
        var prepared _pkg_std__channel__PreparedOperations___isize = std_channel_prepare_T_isize(operations)
        var t3 _goml_Tuple4_9Slice_int_18Slice_Receiver_int_16Slice_Sender_int_Slice_int = std_channel_prepared_slices_T_isize(prepared)
        var t4 []int = t3._0
        var t5 []<-chan int = t3._1
        var t6 []chan<- int = t3._2
        var t7 []int = t3._3
        var t8 _goml_Tuple5_int_int_int_bool_bool = func(p0 []int, p1 []<-chan int, p2 []chan<- int, p3 []int) _goml_Tuple5_int_int_int_bool_bool {
            var index int = 0
            var receive_index int = 0
            var send_index int = 0
            var value int
            var open bool
            var selected bool
            var cases []_goml_reflect.SelectCase = make([]_goml_reflect.SelectCase, 2)
            cases[1] = _goml_reflect.SelectCase{
                Dir: _goml_reflect.SelectDefault,
            }
            var chosen int
            var received _goml_reflect.Value
            for {
                if index >= len(p0) {
                    break
                }
                if p0[index] == 0 {
                    cases[0] = _goml_reflect.SelectCase{
                        Dir: _goml_reflect.SelectRecv,
                        Chan: _goml_reflect.ValueOf(p1[receive_index]),
                    }
                    chosen, received, open = _goml_reflect.Select(cases)
                    if chosen == 0 {
                        value = received.Interface().(int)
                        selected = true
                    }
                    receive_index = receive_index + 1
                } else {
                    cases[0] = _goml_reflect.SelectCase{
                        Dir: _goml_reflect.SelectSend,
                        Chan: _goml_reflect.ValueOf(p2[send_index]),
                        Send: _goml_reflect.ValueOf(p3[send_index]),
                    }
                    chosen, received, open = _goml_reflect.Select(cases)
                    if chosen == 0 {
                        selected = true
                    }
                    send_index = send_index + 1
                }
                if selected {
                    return _goml_Tuple5_int_int_int_bool_bool{
                        _0: index,
                        _1: p0[index],
                        _2: value,
                        _3: open,
                        _4: true,
                    }
                }
                index = index + 1
            }
            return _goml_Tuple5_int_int_int_bool_bool{
                _0: -1,
                _1: -1,
                _2: value,
                _3: false,
                _4: false,
            }
        }(t4, t5, t6, t7)
        var t9 int = t8._0
        var t10 int = t8._1
        var t11 int = t8._2
        var t12 bool = t8._3
        var t13 bool = t8._4
        var t14 _pkg_Option___std__channel__Selection___isize
        if t13 {
            var t16 _pkg_std__channel__Selection___isize
            var t18 bool = t10 == 0
            if t18 {
                var t19 _goml_Option__isize
                if t12 {
                    var t21 _goml_Option__isize = _goml_Option__isize{
                        _p0: t11,
                        _tag: 1,
                    }
                    t19 = t21
                } else {
                    t19 = _goml_Option__isize{
                        _tag: 0,
                    }
                }
                var t20 _pkg_std__channel__Selection___isize = _goml_Received{
                    _0: t9,
                    _1: t19,
                }
                t16 = t20
            } else {
                var t22 _pkg_std__channel__Selection___isize = _goml_Sent{
                    _0: t9,
                }
                t16 = t22
            }
            var t17 _pkg_Option___std__channel__Selection___isize = _pkg_Option___std__channel__Selection___isize{
                _p0: t16,
                _tag: 1,
            }
            t14 = t17
        } else {
            t14 = _pkg_Option___std__channel__Selection___isize{
                _tag: 0,
            }
        }
        var t15 _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f = _pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94{
            _0: t14,
        }
        return t15
    }
}

func _goml_Vec_std_channel_Operation_isize_len(self *_goml_vec__pkg_std__channel__Operation___isize) int {
    var t0 int = vec_len___pkg_std__channel__Operation___isize(self)
    return t0
}

func std_channel_try_select_T_isize(operations []_pkg_std__channel__Operation___isize) _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f {
    var t0 int
    var t32 int = len(operations)
    t0 = t32
    var t1 bool = t0 == 0
    if t1 {
        var t2 _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f = _pkg_Result___Option___std___std__channel__SelectError_Err_h522303808b3c43c6acd9{
            _0: _pkg_std__channel__SelectError{
                _tag: 0,
            },
        }
        return t2
    } else {
        var t3 int
        var t31 int = len(operations)
        t3 = t31
        var t4_lhs int = _pkg_std__channel__MAX_SELECT_CASES
        var t4_rhs int = 1
        var t4 int = t4_lhs - t4_rhs
        var t5 bool = t3 > t4
        if t5 {
            var t6 int
            var t10 int = len(operations)
            t6 = t10
            var t7_lhs int = _pkg_std__channel__MAX_SELECT_CASES
            var t7_rhs int = 1
            var t7 int = t7_lhs - t7_rhs
            var t8 _pkg_std__channel__SelectError = _pkg_std__channel__SelectError{
                _p0: t6,
                _p1: t7,
                _tag: 1,
            }
            var t9 _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f = _pkg_Result___Option___std___std__channel__SelectError_Err_h522303808b3c43c6acd9{
                _0: t8,
            }
            return t9
        } else {
            var prepared _pkg_std__channel__PreparedOperations___isize = std_channel_prepare_T_isize(operations)
            var t11 _goml_Tuple4_9Slice_int_18Slice_Receiver_int_16Slice_Sender_int_Slice_int = std_channel_prepared_slices_T_isize(prepared)
            var t12 []int = t11._0
            var t13 []<-chan int = t11._1
            var t14 []chan<- int = t11._2
            var t15 []int = t11._3
            var t16 _goml_Tuple5_int_int_int_bool_bool = func(p0 []int, p1 []<-chan int, p2 []chan<- int, p3 []int) _goml_Tuple5_int_int_int_bool_bool {
                var cases []_goml_reflect.SelectCase = make([]_goml_reflect.SelectCase, len(p0) + 1)
                var index int = 0
                var receive_index int = 0
                var send_index int = 0
                for {
                    if index >= len(p0) {
                        break
                    }
                    if p0[index] == 0 {
                        cases[index] = _goml_reflect.SelectCase{
                            Dir: _goml_reflect.SelectRecv,
                            Chan: _goml_reflect.ValueOf(p1[receive_index]),
                        }
                        receive_index = receive_index + 1
                    } else {
                        cases[index] = _goml_reflect.SelectCase{
                            Dir: _goml_reflect.SelectSend,
                            Chan: _goml_reflect.ValueOf(p2[send_index]),
                            Send: _goml_reflect.ValueOf(p3[send_index]),
                        }
                        send_index = send_index + 1
                    }
                    index = index + 1
                }
                cases[len(p0)] = _goml_reflect.SelectCase{
                    Dir: _goml_reflect.SelectDefault,
                }
                var chosen int
                var received _goml_reflect.Value
                var open bool
                chosen, received, open = _goml_reflect.Select(cases)
                var value int
                if chosen == len(p0) {
                    return _goml_Tuple5_int_int_int_bool_bool{
                        _0: -1,
                        _1: -1,
                        _2: value,
                        _3: false,
                        _4: false,
                    }
                }
                if p0[chosen] == 0 {
                    value = received.Interface().(int)
                }
                return _goml_Tuple5_int_int_int_bool_bool{
                    _0: chosen,
                    _1: p0[chosen],
                    _2: value,
                    _3: open,
                    _4: true,
                }
            }(t12, t13, t14, t15)
            var t17 int = t16._0
            var t18 int = t16._1
            var t19 int = t16._2
            var t20 bool = t16._3
            var t21 bool = t16._4
            var t22 _pkg_Option___std__channel__Selection___isize
            if t21 {
                var t24 _pkg_std__channel__Selection___isize
                var t26 bool = t18 == 0
                if t26 {
                    var t27 _goml_Option__isize
                    if t20 {
                        var t29 _goml_Option__isize = _goml_Option__isize{
                            _p0: t19,
                            _tag: 1,
                        }
                        t27 = t29
                    } else {
                        t27 = _goml_Option__isize{
                            _tag: 0,
                        }
                    }
                    var t28 _pkg_std__channel__Selection___isize = _goml_Received{
                        _0: t17,
                        _1: t27,
                    }
                    t24 = t28
                } else {
                    var t30 _pkg_std__channel__Selection___isize = _goml_Sent{
                        _0: t17,
                    }
                    t24 = t30
                }
                var t25 _pkg_Option___std__channel__Selection___isize = _pkg_Option___std__channel__Selection___isize{
                    _p0: t24,
                    _tag: 1,
                }
                t22 = t25
            } else {
                t22 = _pkg_Option___std__channel__Selection___isize{
                    _tag: 0,
                }
            }
            var t23 _pkg_Result___Option___std___e___std__channel__SelectError_haf66f7b8809715f6c37f = _pkg_Result___Option___std____std__channel__SelectError_Ok_h2ccc3361045de895ad94{
                _0: t22,
            }
            return t23
        }
    }
}

func _goml_Channel_isize_sender(self chan int) chan<- int {
    var t0 chan<- int = func(p0 chan int) chan<- int {
        return p0
    }(self)
    return t0
}

func std_channel_select_T_isize(operations []_pkg_std__channel__Operation___isize) _pkg_Result___std__channel__Selection___isize___std__channel__SelectError {
    var t0 int
    var t27 int = len(operations)
    t0 = t27
    var t1 bool = t0 == 0
    if t1 {
        var t2 _pkg_Result___std__channel__Selection___isize___std__channel__SelectError = _pkg_Result___std__channel__Selection___isize___std__channel__SelectError{
            _p1: _pkg_std__channel__SelectError{
                _tag: 0,
            },
            _tag: 1,
        }
        return t2
    } else {
        var t3 int
        var t26 int = len(operations)
        t3 = t26
        var t4 bool = t3 > _pkg_std__channel__MAX_SELECT_CASES
        if t4 {
            var t5 int
            var t8 int = len(operations)
            t5 = t8
            var t6 _pkg_std__channel__SelectError = _pkg_std__channel__SelectError{
                _p0: t5,
                _p1: _pkg_std__channel__MAX_SELECT_CASES,
                _tag: 1,
            }
            var t7 _pkg_Result___std__channel__Selection___isize___std__channel__SelectError = _pkg_Result___std__channel__Selection___isize___std__channel__SelectError{
                _p1: t6,
                _tag: 1,
            }
            return t7
        } else {
            var prepared _pkg_std__channel__PreparedOperations___isize = std_channel_prepare_T_isize(operations)
            var t9 _goml_Tuple4_9Slice_int_18Slice_Receiver_int_16Slice_Sender_int_Slice_int = std_channel_prepared_slices_T_isize(prepared)
            var t10 []int = t9._0
            var t11 []<-chan int = t9._1
            var t12 []chan<- int = t9._2
            var t13 []int = t9._3
            var t14 _goml_Tuple5_int_int_int_bool_bool = func(p0 []int, p1 []<-chan int, p2 []chan<- int, p3 []int) _goml_Tuple5_int_int_int_bool_bool {
                var cases []_goml_reflect.SelectCase = make([]_goml_reflect.SelectCase, len(p0))
                var index int = 0
                var receive_index int = 0
                var send_index int = 0
                for {
                    if index >= len(p0) {
                        break
                    }
                    if p0[index] == 0 {
                        cases[index] = _goml_reflect.SelectCase{
                            Dir: _goml_reflect.SelectRecv,
                            Chan: _goml_reflect.ValueOf(p1[receive_index]),
                        }
                        receive_index = receive_index + 1
                    } else {
                        cases[index] = _goml_reflect.SelectCase{
                            Dir: _goml_reflect.SelectSend,
                            Chan: _goml_reflect.ValueOf(p2[send_index]),
                            Send: _goml_reflect.ValueOf(p3[send_index]),
                        }
                        send_index = send_index + 1
                    }
                    index = index + 1
                }
                var chosen int
                var received _goml_reflect.Value
                var open bool
                chosen, received, open = _goml_reflect.Select(cases)
                var value int
                if p0[chosen] == 0 {
                    value = received.Interface().(int)
                }
                return _goml_Tuple5_int_int_int_bool_bool{
                    _0: chosen,
                    _1: p0[chosen],
                    _2: value,
                    _3: open,
                    _4: true,
                }
            }(t10, t11, t12, t13)
            var t15 int = t14._0
            var t16 int = t14._1
            var t17 int = t14._2
            var t18 bool = t14._3
            var t19 _pkg_std__channel__Selection___isize
            var t21 bool = t16 == 0
            if t21 {
                var t22 _goml_Option__isize
                if t18 {
                    var t24 _goml_Option__isize = _goml_Option__isize{
                        _p0: t17,
                        _tag: 1,
                    }
                    t22 = t24
                } else {
                    t22 = _goml_Option__isize{
                        _tag: 0,
                    }
                }
                var t23 _pkg_std__channel__Selection___isize = _goml_Received{
                    _0: t15,
                    _1: t22,
                }
                t19 = t23
            } else {
                var t25 _pkg_std__channel__Selection___isize = _goml_Sent{
                    _0: t15,
                }
                t19 = t25
            }
            var t20 _pkg_Result___std__channel__Selection___isize___std__channel__SelectError = _pkg_Result___std__channel__Selection___isize___std__channel__SelectError{
                _p0: t19,
                _tag: 0,
            }
            return t20
        }
    }
}

func _goml_Channel_isize_recv(self chan int) _goml_Option__isize {
    var t0 _goml_Tuple2_int_bool = func(p0 chan int) _goml_Tuple2_int_bool {
        var value int
        var ok bool
        value, ok = <-p0
        return _goml_Tuple2_int_bool{
            _0: value,
            _1: ok,
        }
    }(self)
    var t1 int = t0._0
    var t2 bool = t0._1
    if t2 {
        var t3 _goml_Option__isize = _goml_Option__isize{
            _p0: t1,
            _tag: 1,
        }
        return t3
    } else {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func std_channel_prepare_T_isize(operations []_pkg_std__channel__Operation___isize) _pkg_std__channel__PreparedOperations___isize {
    var t0 int
    var t16 int = len(operations)
    t0 = t16
    var kinds *_goml_vec_int
    var t15 *_goml_vec_int = vec_with_capacity__int(t0)
    kinds = t15
    var receivers *_goml_vec_Receiver_int
    var t14 *_goml_vec_Receiver_int = vec_new__Receiver_int()
    receivers = t14
    var senders *_goml_vec_Sender_int
    var t13 *_goml_vec_Sender_int = vec_new__Sender_int()
    senders = t13
    var values *_goml_vec_int
    var t12 *_goml_vec_int = vec_new__int()
    values = t12
    var for_limit int = len(operations)
    var for_index int = 0
    Loop_loop0:
    for {
        var t2 bool = for_index < for_limit
        if t2 {
            var for_item _pkg_std__channel__Operation___isize = operations[for_index]
            var t3 int = for_index + 1
            for_index = t3
            switch for_item.(type) {
            case _goml_Receive:
                var t4 <-chan int = for_item.(_goml_Receive)._0
                var elem int = 0
                vec_push__int(kinds, elem)
                vec_push__Receiver_int(receivers, t4)
                continue
            case _goml_Send:
                var t7 chan<- int = for_item.(_goml_Send)._0
                var t8 int = for_item.(_goml_Send)._1
                var elem_1 int = 1
                vec_push__int(kinds, elem_1)
                vec_push__Sender_int(senders, t7)
                vec_push__int(values, t8)
                continue
            default:
                panic("non-exhaustive match")
            }
        } else {
            break Loop_loop0
        }
    }
    var t1 _pkg_std__channel__PreparedOperations___isize = _pkg_std__channel__PreparedOperations___isize{
        kinds: kinds,
        receivers: receivers,
        senders: senders,
        values: values,
    }
    return t1
}

func std_channel_prepared_slices_T_isize(prepared _pkg_std__channel__PreparedOperations___isize) _goml_Tuple4_9Slice_int_18Slice_Receiver_int_16Slice_Sender_int_Slice_int {
    var t0 *_goml_vec_int = prepared.kinds
    var t1 *_goml_vec_int = prepared.kinds
    var t2 int
    var t20 int = vec_len__int(t1)
    t2 = t20
    var t3 []int = func(p0 *_goml_vec_int, p1 int, p2 int) []int {
        var view []int = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(t0, 0, t2)
    var t4 *_goml_vec_Receiver_int = prepared.receivers
    var t5 *_goml_vec_Receiver_int = prepared.receivers
    var t6 int
    var t19 int = vec_len__Receiver_int(t5)
    t6 = t19
    var t7 []<-chan int = func(p0 *_goml_vec_Receiver_int, p1 int, p2 int) []<-chan int {
        var view []<-chan int = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(t4, 0, t6)
    var t8 *_goml_vec_Sender_int = prepared.senders
    var t9 *_goml_vec_Sender_int = prepared.senders
    var t10 int
    var t18 int = vec_len__Sender_int(t9)
    t10 = t18
    var t11 []chan<- int = func(p0 *_goml_vec_Sender_int, p1 int, p2 int) []chan<- int {
        var view []chan<- int = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(t8, 0, t10)
    var t12 *_goml_vec_int = prepared.values
    var t13 *_goml_vec_int = prepared.values
    var t14 int
    var t17 int = vec_len__int(t13)
    t14 = t17
    var t15 []int = func(p0 *_goml_vec_int, p1 int, p2 int) []int {
        var view []int = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(t12, 0, t14)
    var t16 _goml_Tuple4_9Slice_int_18Slice_Receiver_int_16Slice_Sender_int_Slice_int = _goml_Tuple4_9Slice_int_18Slice_Receiver_int_16Slice_Sender_int_Slice_int{
        _0: t3,
        _1: t7,
        _2: t11,
        _3: t15,
    }
    return t16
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
