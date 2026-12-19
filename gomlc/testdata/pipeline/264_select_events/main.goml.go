package main

import (
    _goml_fmt "fmt"
    _goml_debug "runtime/debug"
    _goml_context "context"
    _goml_os "os"
    _goml_sync "sync"
    _goml_time "time"
)

type _goml_panic_info struct {
    value any
    message string
    stack string
}

func (info *_goml_panic_info) Error() string {
    return info.message
}

func (info *_goml_panic_info) GomlPanicValue() any {
    return info.value
}

func (info *_goml_panic_info) GomlPanicMessage() string {
    return info.message
}

func (info *_goml_panic_info) GomlPanicStack() string {
    return info.stack
}

type _goml_panic_payload interface {
    GomlPanicValue() any
    GomlPanicMessage() string
    GomlPanicStack() string
}

var _goml_time_timer_mutex _goml_sync.Mutex = _goml_sync.Mutex{}

var _goml_time_timer_registry map[int64]*_goml_time.Timer = make(map[int64]*_goml_time.Timer)

var _goml_time_timer_next_id int64 = 1

func _goml_time_timer_fire(id int64, ready chan struct{}) struct{} {
    _goml_time_timer_mutex.Lock()
    var timer *_goml_time.Timer = _goml_time_timer_registry[id]
    if timer != nil {
        delete(_goml_time_timer_registry, id)
        close(ready)
    }
    _goml_time_timer_mutex.Unlock()
    return struct{}{}
}

type _goml_task_scope_state struct {
    mu _goml_sync.Mutex
    wg _goml_sync.WaitGroup
    state int
    ctx _goml_context.Context
    cancel _goml_context.CancelFunc
    panicked bool
    panic_value any
}

var _goml_task_registry_mutex _goml_sync.Mutex = _goml_sync.Mutex{}

var _goml_task_registry map[int64]*_goml_task_scope_state = make(map[int64]*_goml_task_scope_state)

var _goml_task_next_id int64 = 1

func _goml_task_lookup(id int64) *_goml_task_scope_state {
    _goml_task_registry_mutex.Lock()
    var scope *_goml_task_scope_state = _goml_task_registry[id]
    _goml_task_registry_mutex.Unlock()
    return scope
}

func _goml_task_context(id int64) _goml_context.Context {
    var scope *_goml_task_scope_state = _goml_task_lookup(id)
    if scope != nil {
        return scope.ctx
    }
    var ctx _goml_context.Context
    var cancel _goml_context.CancelFunc
    ctx, cancel = _goml_context.WithCancel(_goml_context.Background())
    cancel()
    return ctx
}

func _goml_task_record_panic(scope *_goml_task_scope_state, value any) {
    scope.mu.Lock()
    if !scope.panicked {
        scope.panicked = true
        scope.panic_value = value
    }
    scope.mu.Unlock()
    scope.cancel()
}

func _goml_task_run(scope *_goml_task_scope_state, body func() struct{}) {
    defer func() {
        var recovered any = recover()
        if recovered != nil {
            _goml_task_record_panic(scope, recovered)
        }
        scope.wg.Done()
    }()
    body()
}

func _goml_runtime_std_panic_raise(message string) struct{} {
    panic(message)
}

func _goml_runtime_std_panic_catch(body func() struct{}, caught func(string, string, func() struct{}) struct{}) struct{} {
    defer func() {
        var recovered any = recover()
        if recovered != nil {
            var info *_goml_panic_info
            switch value := recovered.(type) {
            case *_goml_panic_info:
                info = value
            case _goml_panic_payload:
                info = &_goml_panic_info{
                    value: value.GomlPanicValue(),
                    message: string([]rune(value.GomlPanicMessage())),
                    stack: string([]rune(value.GomlPanicStack())),
                }
            default:
                info = &_goml_panic_info{
                    value: recovered,
                    message: string([]rune(_goml_fmt.Sprint(recovered))),
                    stack: string([]rune(string(_goml_debug.Stack()))),
                }
            }
            caught(info.message, info.stack, func() struct{} {
                panic(info)
            })
        }
    }()
    body()
    return struct{}{}
}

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

func _goml_runtime_std_time_timer_new(nanoseconds int64) _goml_Tuple2_int64_Receiver_unit {
    var ready chan struct{} = make(chan struct{})
    _goml_time_timer_mutex.Lock()
    var id int64 = _goml_time_timer_next_id
    _goml_time_timer_next_id = _goml_time_timer_next_id + 1
    var timer *_goml_time.Timer = _goml_time.AfterFunc(_goml_time.Duration(nanoseconds), func() {
        _goml_time_timer_fire(id, ready)
    })
    _goml_time_timer_registry[id] = timer
    _goml_time_timer_mutex.Unlock()
    return _goml_Tuple2_int64_Receiver_unit{
        _0: id,
        _1: ready,
    }
}

func _goml_runtime_std_time_timer_stop(id int64) bool {
    _goml_time_timer_mutex.Lock()
    var timer *_goml_time.Timer = _goml_time_timer_registry[id]
    if timer == nil {
        _goml_time_timer_mutex.Unlock()
        return false
    }
    var stopped bool = timer.Stop()
    if stopped {
        delete(_goml_time_timer_registry, id)
    }
    _goml_time_timer_mutex.Unlock()
    return stopped
}

func _goml_runtime_std_task_scope_new(parent int64) int64 {
    var parent_context _goml_context.Context = _goml_context.Background()
    var parent_missing bool = false
    if parent != 0 {
        var parent_scope *_goml_task_scope_state = _goml_task_lookup(parent)
        if parent_scope != nil {
            parent_context = parent_scope.ctx
        } else {
            parent_missing = true
        }
    }
    var ctx _goml_context.Context
    var cancel _goml_context.CancelFunc
    ctx, cancel = _goml_context.WithCancel(parent_context)
    if parent_missing {
        cancel()
    }
    _goml_task_registry_mutex.Lock()
    var id int64 = _goml_task_next_id
    _goml_task_next_id = _goml_task_next_id + 1
    var scope *_goml_task_scope_state = &_goml_task_scope_state{
        state: 0,
        ctx: ctx,
        cancel: cancel,
    }
    _goml_task_registry[id] = scope
    _goml_task_registry_mutex.Unlock()
    return id
}

func _goml_runtime_std_task_scope_run(scope_id int64, body func() struct{}) struct{} {
    var scope *_goml_task_scope_state = _goml_task_lookup(scope_id)
    func() {
        defer func() {
            var recovered any = recover()
            if recovered != nil {
                _goml_task_record_panic(scope, recovered)
            }
        }()
        body()
    }()
    return struct{}{}
}

func _goml_runtime_std_task_scope_spawn(scope_id int64, body func() struct{}) bool {
    var scope *_goml_task_scope_state = _goml_task_lookup(scope_id)
    if scope == nil {
        panic("task scope is closed")
    }
    scope.mu.Lock()
    if scope.state != 0 {
        scope.mu.Unlock()
        panic("task scope is closed")
    }
    scope.wg.Add(1)
    scope.mu.Unlock()
    go _goml_task_run(scope, body)
    return true
}

func _goml_runtime_std_task_scope_cancel(scope_id int64) struct{} {
    var scope *_goml_task_scope_state = _goml_task_lookup(scope_id)
    if scope != nil {
        scope.cancel()
    }
    return struct{}{}
}

func _goml_runtime_std_task_scope_finish(scope_id int64) struct{} {
    var scope *_goml_task_scope_state = _goml_task_lookup(scope_id)
    if scope == nil {
        return struct{}{}
    }
    scope.mu.Lock()
    if scope.state == 0 {
        scope.state = 1
    }
    scope.mu.Unlock()
    scope.wg.Wait()
    scope.cancel()
    scope.mu.Lock()
    var panicked bool = scope.panicked
    var panic_value any = scope.panic_value
    scope.state = 2
    scope.mu.Unlock()
    _goml_task_registry_mutex.Lock()
    delete(_goml_task_registry, scope_id)
    _goml_task_registry_mutex.Unlock()
    if panicked {
        panic(panic_value)
    }
    return struct{}{}
}

func _goml_runtime_std_task_scope_done(scope_id int64) <-chan struct{} {
    return _goml_task_context(scope_id).Done()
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

type _goml_vec_int struct {
    items []int
}

type _goml_ref_Option__unit struct {
    value _goml_Option__unit
}

func ref__Option__unit(value _goml_Option__unit) *_goml_ref_Option__unit {
    return &_goml_ref_Option__unit{
        value: value,
    }
}

func ref_get__Option__unit(reference *_goml_ref_Option__unit) _goml_Option__unit {
    return reference.value
}

func ref_set__Option__unit(reference *_goml_ref_Option__unit, value _goml_Option__unit) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref__pkg_Option___Result___isize___std__panic__Panic struct {
    value _pkg_Option___Result___isize___std__panic__Panic
}

func ref___pkg_Option___Result___isize___std__panic__Panic(value _pkg_Option___Result___isize___std__panic__Panic) *_goml_ref__pkg_Option___Result___isize___std__panic__Panic {
    return &_goml_ref__pkg_Option___Result___isize___std__panic__Panic{
        value: value,
    }
}

func ref_get___pkg_Option___Result___isize___std__panic__Panic(reference *_goml_ref__pkg_Option___Result___isize___std__panic__Panic) _pkg_Option___Result___isize___std__panic__Panic {
    return reference.value
}

func ref_set___pkg_Option___Result___isize___std__panic__Panic(reference *_goml_ref__pkg_Option___Result___isize___std__panic__Panic, value _pkg_Option___Result___isize___std__panic__Panic) struct{} {
    reference.value = value
    return struct{}{}
}

type _goml_ref_int struct {
    value int
}

type _goml_ref__pkg_Option___std__utf8__Utf8Error struct {
    value _pkg_Option___std__utf8__Utf8Error
}

type _goml_ref_bool struct {
    value bool
}

type _goml_ref_string struct {
    value string
}

type _goml_ref_Option__isize struct {
    value _goml_Option__isize
}

type _goml_Tuple2_int64_Receiver_unit struct {
    _0 int64
    _1 <-chan struct{}
}

type _goml_Tuple2_unit_bool struct {
    _0 struct{}
    _1 bool
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
}

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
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

type _pkg_std__internal__task__ScopeHandle struct {
    id int64
}

type _pkg_std__internal__task__CancelToken struct {
    id int64
}

type _pkg_std__panic__Panic struct {
    message string
    stack string
    rethrow func() struct{}
}

type _pkg_std__task__CancelToken struct {
    value _pkg_std__internal__task__CancelToken
}

type _pkg_std__task__Scope struct {
    handle _pkg_std__internal__task__ScopeHandle
}

type _pkg_std__task__ConcurrencyLimit struct {
    slots chan struct{}
}

type _pkg_std__unicode__Range struct {
    low uint32
    high uint32
    stride uint32
}

type _pkg_std__unicode__RangeTable struct {
    data string
}

type _pkg_std__unicode__CaseMapping struct {
    from rune
    upper rune
    lower rune
    title rune
}

type _pkg_std__unicode__SpecialCase struct {
    data string
}

type _pkg_std__bytes__BoundsError struct {
    offset_value int
    needed_value int
    length_value int
}

type _pkg_std__bytes__Builder struct {
    values *_goml_vec_uint8
}

type _pkg_std__bytes__Bytes struct {
    values *_goml_vec_uint8
}

type _pkg_std__bytes__FrozenBytes struct {
    values _goml_FrozenVec__u8
    offset int
    length int
}

type _pkg_std__bytes__Finder struct {
    pattern *_goml_vec_uint8
    fallback *_goml_vec_int
}

type _pkg_std__utf8__Utf8Error struct {
    valid_up_to_value int
    error_length_value _goml_Option__isize
}

type _pkg_std__utf8__Decoder struct {
    pending *_goml_vec_uint8
    offset *_goml_ref_int
    failure *_goml_ref__pkg_Option___std__utf8__Utf8Error
    finished *_goml_ref_bool
}

type _pkg_std__io__ErrorDetails struct {
    kind_value _pkg_std__io__ErrorKind
    operation_value string
    context_value _goml_Option__string
    raw_os_code_value _goml_Option__isize
    message_value string
}

type _pkg_std__io__Error struct {
    details _pkg_std__io__ErrorDetails
}

type _pkg_std__io__TransferError struct {
    transferred_value uint
    error_value _pkg_std__io__Error
}

type _pkg_std__io__Cursor struct {
    data _pkg_std__bytes__Bytes
    offset *_goml_ref_int
    limit int
}

type _pkg_std__io__Discard struct {}

type _pkg_std__io__PeekError struct {
    available_value []uint8
    error_value _pkg_std__io__Error
}

type _pkg_std__io__Stdout struct {}

type _pkg_std__io__Stderr struct {}

type _pkg_std__io__Stdin struct {}

type _pkg_std__io__StringReader struct {
    value *_goml_ref_string
    offset *_goml_ref_int
    previous_char *_goml_ref_Option__isize
}

type _pkg_std__io__CopyError struct {
    read_value uint64
    written_value uint64
    cause _pkg_std__io__Error
}

type _pkg_std__io__ReadFragment struct {
    bytes_value []uint8
    end_value _pkg_std__io__FragmentEnd
    consumed_value int
}

type _pkg_std__io__FragmentError struct {
    bytes_value []uint8
    error_value _pkg_std__io__Error
}

type _pkg_std__io__PipePacket struct {
    input []uint8
    consumed int
    reply chan _pkg_Result___isize___std__io__TransferError
}

type _pkg_std__io__PipeState struct {
    read_closed _pkg_Option___std__io__Error
    write_closed _pkg_Option___Option___std__io__Error
    active _pkg_Option___std__io__PipePacket
    changed chan struct{}
}

type _pkg_std__io__PipeReader struct {
    state chan _pkg_std__io__PipeState
}

type _pkg_std__io__PipeWriter struct {
    state chan _pkg_std__io__PipeState
}

type _pkg_std__time__Error struct {
    details _pkg_std__io__ErrorDetails
}

type _pkg_std__time__Duration struct {
    nanoseconds int64
}

type _pkg_std__time__Timer struct {
    id int64
    ready <-chan struct{}
}

type _pkg_std__time__Instant struct {
    nanoseconds int64
}

type _pkg_std__time__SystemTime struct {
    unix_nanoseconds int64
}

type _pkg_std__task__Task___isize struct {
    result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
    ready chan struct{}
}

type closure_env_main_1 struct {}

type closure_env_main_0 struct {}

type closure_env_main_2 struct {}

type closure_env_std_task_Scope_spawn_0 struct {
    task _pkg_std__task__Task___isize
    token _pkg_std__task__CancelToken
    body func(_pkg_std__task__CancelToken) int
}

type closure_env_std_task_run_scope_T_0 struct {
    result *_goml_ref_Option__unit
    body func(_pkg_std__task__Scope) struct{}
    handle _pkg_std__internal__task__ScopeHandle
}

type closure_env_std_task_Task_isize_run_0 struct {
    body func(_pkg_std__task__CancelToken) int
    token _pkg_std__task__CancelToken
}

type closure_env_std_panic_catch_T_isize_0 struct {
    result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
    body func() int
}

type closure_env_std_panic_catch_T_isize_1 struct {
    result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
}

type _goml_FrozenVec__u8 struct {
    values *_goml_vec_uint8
}

type _goml_Ordering uint8

type _pkg_std__unicode__TableError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__unicode__Case uint8

type _pkg_std__bytes__TransformError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__utf8__Prefix struct {
    _p1 int
    _p0 rune
    _tag uint8
}

type _pkg_std__utf8__DecoderError interface {
    is_pkg_std__utf8__DecoderError()
}

type _goml_InvalidUtf8 struct {
    _0 _pkg_std__utf8__Utf8Error
}

func (_ _goml_InvalidUtf8) is_pkg_std__utf8__DecoderError() {}

type _goml_Finished struct {}

func (_ _goml_Finished) is_pkg_std__utf8__DecoderError() {}

type _goml_OffsetOverflow struct {}

func (_ _goml_OffsetOverflow) is_pkg_std__utf8__DecoderError() {}

type _pkg_std__io__ErrorKind uint8

type _pkg_std__io__ScanStep interface {
    is_pkg_std__io__ScanStep()
}

type _goml_More struct {
    _0 int
}

func (_ _goml_More) is_pkg_std__io__ScanStep() {}

type _goml_Token struct {
    _0 int
    _1 int
    _2 int
}

func (_ _goml_Token) is_pkg_std__io__ScanStep() {}

type _goml_Emit struct {
    _0 int
    _1 _pkg_std__bytes__Bytes
}

func (_ _goml_Emit) is_pkg_std__io__ScanStep() {}

type _goml_Final struct {
    _0 _goml_Option__tuple_isize_and_isize
}

func (_ _goml_Final) is_pkg_std__io__ScanStep() {}

type _pkg_std__io__SeekFrom struct {
    _p0 int
    _tag uint8
}

type _pkg_std__io__FragmentEnd uint8

type _goml_Option__unit uint8

const (
    _goml_Option__unit_None _goml_Option__unit = 0
    _goml_Option__unit_Some _goml_Option__unit = 1
)

type _pkg_Result___isize___std__panic__Panic interface {
    is_pkg_Result___isize___std__panic__Panic()
}

type _pkg_Result___isize___std__panic__Panic_Ok struct {
    _0 int
}

func (_ _pkg_Result___isize___std__panic__Panic_Ok) is_pkg_Result___isize___std__panic__Panic() {}

type _pkg_Result___isize___std__panic__Panic_Err struct {
    _0 _pkg_std__panic__Panic
}

func (_ _pkg_Result___isize___std__panic__Panic_Err) is_pkg_Result___isize___std__panic__Panic() {}

type _pkg_Option___Result___isize___std__panic__Panic struct {
    _p0 _pkg_Result___isize___std__panic__Panic
    _tag uint8
}

type _pkg_Option___std__time__Duration struct {
    _p0 _pkg_std__time__Duration
    _tag uint8
}

type _goml_Option__tuple_isize_and_isize struct {
    _p0 _goml_Tuple2_int_int
    _tag uint8
}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _pkg_Option___std__utf8__Utf8Error struct {
    _p0 _pkg_std__utf8__Utf8Error
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

type _pkg_Result___isize___std__io__TransferError interface {
    is_pkg_Result___isize___std__io__TransferError()
}

type _pkg_Result___isize___std__io__TransferError_Ok struct {
    _0 int
}

func (_ _pkg_Result___isize___std__io__TransferError_Ok) is_pkg_Result___isize___std__io__TransferError() {}

type _pkg_Result___isize___std__io__TransferError_Err struct {
    _0 _pkg_std__io__TransferError
}

func (_ _pkg_Result___isize___std__io__TransferError_Err) is_pkg_Result___isize___std__io__TransferError() {}

type _pkg_Option___std__io__Error interface {
    is_pkg_Option___std__io__Error()
}

type _pkg_Option___std__io__Error_None struct {}

func (_ _pkg_Option___std__io__Error_None) is_pkg_Option___std__io__Error() {}

type _pkg_Option___std__io__Error_Some struct {
    _0 _pkg_std__io__Error
}

func (_ _pkg_Option___std__io__Error_Some) is_pkg_Option___std__io__Error() {}

type _pkg_Option___Option___std__io__Error struct {
    _p0 _pkg_Option___std__io__Error
    _tag uint8
}

type _pkg_Option___std__io__PipePacket struct {
    _p0 _pkg_std__io__PipePacket
    _tag uint8
}

func main0() struct{} {
    var t0 _pkg_std__time__Duration
    var t36 _pkg_std__time__Duration = _pkg_std__time__Duration{
        nanoseconds: 0,
    }
    t0 = t36
    var timer _pkg_std__time__Timer
    var t31 int64 = std_time_Duration_as_nanoseconds(t0)
    var t32 _goml_Tuple2_int64_Receiver_unit = std_internal_host_timer_new(t31)
    var t33 int64 = t32._0
    var t34 <-chan struct{} = t32._1
    var t35 _pkg_std__time__Timer = _pkg_std__time__Timer{
        id: t33,
        ready: t34,
    }
    timer = t35
    var t1 <-chan struct{}
    var t30 <-chan struct{} = timer.ready
    t1 = t30
    var ignored_1_open bool
    select {
    case _, ignored_1_open = <-t1:
        if ignored_1_open {}
        var value_3 int = 1
        var t28 string = _goml_ToString_isize_to_string(value_3)
        _goml_runtime_core_string_println(t28)
    }
    var t2 _pkg_std__time__Duration
    var value_2 int64 = 60
    var t27 _pkg_std__time__Duration = std_time_Duration_saturating_from_seconds(value_2)
    t2 = t27
    var stopped _pkg_std__time__Timer
    var t22 int64 = std_time_Duration_as_nanoseconds(t2)
    var t23 _goml_Tuple2_int64_Receiver_unit = std_internal_host_timer_new(t22)
    var t24 int64 = t23._0
    var t25 <-chan struct{} = t23._1
    var t26 _pkg_std__time__Timer = _pkg_std__time__Timer{
        id: t24,
        ready: t25,
    }
    stopped = t26
    var t3 bool
    var t20 int64 = stopped.id
    var t21 bool = std_internal_host_timer_stop(t20)
    t3 = t21
    var t18 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t18)
    var t4 <-chan struct{}
    var t17 <-chan struct{} = stopped.ready
    t4 = t17
    var ignored_open bool
    select {
    case _, ignored_open = <-t4:
        if ignored_open {}
        var value int = 2
        var t13 string = _goml_ToString_isize_to_string(value)
        _goml_runtime_core_string_println(t13)
    default:
        var value_1 int = 3
        var t15 string = _goml_ToString_isize_to_string(value_1)
        _goml_runtime_core_string_println(t15)
    }
    var t5 closure_env_main_0 = closure_env_main_0{}
    var t6 func(_pkg_std__task__Scope) struct{} = func(p0 _pkg_std__task__Scope) struct{} {
        return closure_main_0_apply(t5, p0)
    }
    var t11 _pkg_std__internal__task__ScopeHandle = std_internal_task_root_scope()
    std_task_run_scope_T_unit(t11, t6)
    var t7 closure_env_main_2 = closure_env_main_2{}
    var t8 func(_pkg_std__task__Scope) struct{} = func(p0 _pkg_std__task__Scope) struct{} {
        return closure_main_2_apply(t7, p0)
    }
    var t9 _pkg_std__internal__task__ScopeHandle = std_internal_task_root_scope()
    std_task_run_scope_T_unit(t9, t8)
    return struct{}{}
}

func std_time_Duration_zero() _pkg_std__time__Duration {
    var t0 _pkg_std__time__Duration = _pkg_std__time__Duration{
        nanoseconds: 0,
    }
    return t0
}

func std_task_Scope_token(self _pkg_std__task__Scope) _pkg_std__task__CancelToken {
    var t0 _pkg_std__internal__task__ScopeHandle = self.handle
    var t1 _pkg_std__internal__task__CancelToken
    var t3 int64 = t0.id
    var t4 _pkg_std__internal__task__CancelToken = _pkg_std__internal__task__CancelToken{
        id: t3,
    }
    t1 = t4
    var t2 _pkg_std__task__CancelToken = _pkg_std__task__CancelToken{
        value: t1,
    }
    return t2
}

func std_internal_host_timer_new(value int64) _goml_Tuple2_int64_Receiver_unit {
    var t0 _goml_Tuple2_int64_Receiver_unit = _goml_runtime_std_time_timer_new(value)
    return t0
}

func std_time_Duration_as_nanoseconds(self _pkg_std__time__Duration) int64 {
    var t0 int64 = self.nanoseconds
    return t0
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func std_time_Duration_saturating_from_seconds(value int64) _pkg_std__time__Duration {
    var scale int64 = 1000000000
    var t0 _pkg_Option___std__time__Duration = std_time_Duration_checked_scaled(value, scale)
    switch t0._tag {
    case 0:
        var t1 bool = value < 0
        if t1 {
            var t2 _pkg_std__time__Duration = std_time_Duration_zero()
            return t2
        } else {
            var t3 _pkg_std__time__Duration = std_time_Duration_from_nanoseconds(9223372036854775807)
            return t3
        }
    case 1:
        var t4 _pkg_std__time__Duration = t0._p0
        return t4
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func std_internal_host_timer_stop(id int64) bool {
    var t0 bool = _goml_runtime_std_time_timer_stop(id)
    return t0
}

func std_task_run_scope_T_unit(handle _pkg_std__internal__task__ScopeHandle, body func(_pkg_std__task__Scope) struct{}) struct{} {
    var result *_goml_ref_Option__unit
    var t8 *_goml_ref_Option__unit = ref__Option__unit(_goml_Option__unit_None)
    result = t8
    var t0 closure_env_std_task_run_scope_T_0 = closure_env_std_task_run_scope_T_0{
        result: result,
        body: body,
        handle: handle,
    }
    var t1 func() struct{} = func() struct{} {
        return closure_std_task_run_scope_T_0_apply(t0)
    }
    var t4 int64 = handle.id
    std_internal_task_scope_run(t4, t1)
    var t6 int64 = handle.id
    std_internal_task_scope_finish(t6)
    var t2 _goml_Option__unit = _goml_Ref_Option_unit_get(result)
    switch t2 {
    case _goml_Option__unit_None:
        std_panic_raise("scope completed without a result")
        panic("unreachable")
    case _goml_Option__unit_Some:
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func std_internal_task_root_scope() _pkg_std__internal__task__ScopeHandle {
    var t0 int64
    var parent int64 = 0
    var t2 int64 = _goml_runtime_std_task_scope_new(parent)
    t0 = t2
    var t1 _pkg_std__internal__task__ScopeHandle = _pkg_std__internal__task__ScopeHandle{
        id: t0,
    }
    return t1
}

func std_task_Task_isize_pending() _pkg_std__task__Task___isize {
    var t0 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
    var t4 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = ref___pkg_Option___Result___isize___std__panic__Panic(_pkg_Option___Result___isize___std__panic__Panic{
        _tag: 0,
    })
    t0 = t4
    var t1 chan struct{}
    var capacity int = 0
    var t3 chan struct{} = func(p0 int) chan struct{} {
        return make(chan struct{}, p0)
    }(capacity)
    t1 = t3
    var t2 _pkg_std__task__Task___isize = _pkg_std__task__Task___isize{
        result: t0,
        ready: t1,
    }
    return t2
}

func std_internal_task_spawn(scope _pkg_std__internal__task__ScopeHandle, body func() struct{}) struct{} {
    var t0 int64 = scope.id
    _goml_runtime_std_task_scope_spawn(t0, body)
    return struct{}{}
}

func _goml_Channel_unit_receiver(self chan struct{}) <-chan struct{} {
    var t0 <-chan struct{} = func(p0 chan struct{}) <-chan struct{} {
        return p0
    }(self)
    return t0
}

func _goml_Channel_unit_recv(self chan struct{}) _goml_Option__unit {
    var t0 _goml_Tuple2_unit_bool = func(p0 chan struct{}) _goml_Tuple2_unit_bool {
        var value struct{}
        var ok bool
        value, ok = <-p0
        return _goml_Tuple2_unit_bool{
            _0: value,
            _1: ok,
        }
    }(self)
    var t2 bool = t0._1
    if t2 {
        var t3 _goml_Option__unit = _goml_Option__unit_Some
        return t3
    } else {
        return _goml_Option__unit_None
    }
}

func _goml_Ref_Option_Result_isize_std_panic_Panic_get(self *_goml_ref__pkg_Option___Result___isize___std__panic__Panic) _pkg_Option___Result___isize___std__panic__Panic {
    var t0 _pkg_Option___Result___isize___std__panic__Panic = ref_get___pkg_Option___Result___isize___std__panic__Panic(self)
    return t0
}

func std_panic_raise(message string) struct{} {
    _goml_runtime_std_panic_raise(message)
    panic("unreachable")
}

func std_panic_resume(info _pkg_std__panic__Panic) struct{} {
    var t0 func() struct{} = info.rethrow
    t0()
    panic("unreachable")
}

func std_internal_task_token(scope _pkg_std__internal__task__ScopeHandle) _pkg_std__internal__task__CancelToken {
    var t0 int64 = scope.id
    var t1 _pkg_std__internal__task__CancelToken = _pkg_std__internal__task__CancelToken{
        id: t0,
    }
    return t1
}

func std_internal_task_cancel(scope _pkg_std__internal__task__ScopeHandle) struct{} {
    var t0 int64 = scope.id
    _goml_runtime_std_task_scope_cancel(t0)
    return struct{}{}
}

func std_internal_task_CancelToken_done(self _pkg_std__internal__task__CancelToken) <-chan struct{} {
    var t0 int64 = self.id
    var t1 <-chan struct{} = _goml_runtime_std_task_scope_done(t0)
    return t1
}

func std_panic_catch_T_isize(body func() int) _pkg_Result___isize___std__panic__Panic {
    var result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic
    var t8 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = ref___pkg_Option___Result___isize___std__panic__Panic(_pkg_Option___Result___isize___std__panic__Panic{
        _tag: 0,
    })
    result = t8
    var t0 closure_env_std_panic_catch_T_isize_0 = closure_env_std_panic_catch_T_isize_0{
        result: result,
        body: body,
    }
    var t1 func() struct{} = func() struct{} {
        return closure_std_panic_catch_T_isize_0_apply(t0)
    }
    var t2 closure_env_std_panic_catch_T_isize_1 = closure_env_std_panic_catch_T_isize_1{
        result: result,
    }
    var t3 func(string, string, func() struct{}) struct{} = func(p0 string, p1 string, p2 func() struct{}) struct{} {
        return closure_std_panic_catch_T_isize_1_apply(t2, p0, p1, p2)
    }
    _goml_runtime_std_panic_catch(t1, t3)
    var t4 _pkg_Option___Result___isize___std__panic__Panic
    var t7 _pkg_Option___Result___isize___std__panic__Panic = ref_get___pkg_Option___Result___isize___std__panic__Panic(result)
    t4 = t7
    switch t4._tag {
    case 0:
        var message string = "panic boundary returned without a result"
        _goml_runtime_std_panic_raise(message)
        panic("unreachable")
    case 1:
        var t6 _pkg_Result___isize___std__panic__Panic = t4._p0
        return t6
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Ref_Option_Result_isize_std_panic_Panic_set(self *_goml_ref__pkg_Option___Result___isize___std__panic__Panic, value _pkg_Option___Result___isize___std__panic__Panic) struct{} {
    ref_set___pkg_Option___Result___isize___std__panic__Panic(self, value)
    return struct{}{}
}

func _goml_Channel_unit_close(self chan struct{}) struct{} {
    func(p0 chan struct{}) struct{} {
        close(p0)
        return struct{}{}
    }(self)
    return struct{}{}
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

func std_time_Duration_checked_scaled(value int64, scale int64) _pkg_Option___std__time__Duration {
    var t0 bool = value < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t8 int64 = 9223372036854775807 / scale
        var t9 bool = value > t8
        t1 = t9
    }
    if t1 {
        return _pkg_Option___std__time__Duration{
            _tag: 0,
        }
    } else {
        var t2 int64 = value * scale
        var t3 _pkg_std__time__Duration
        var t5 bool = t2 < 0
        var t6 int64
        if t5 {
            t6 = 0
        } else {
            t6 = t2
        }
        var t7 _pkg_std__time__Duration = _pkg_std__time__Duration{
            nanoseconds: t6,
        }
        t3 = t7
        var t4 _pkg_Option___std__time__Duration = _pkg_Option___std__time__Duration{
            _p0: t3,
            _tag: 1,
        }
        return t4
    }
}

func std_time_Duration_from_nanoseconds(value int64) _pkg_std__time__Duration {
    var t0 bool = value < 0
    var t1 int64
    if t0 {
        t1 = 0
    } else {
        t1 = value
    }
    var t2 _pkg_std__time__Duration = _pkg_std__time__Duration{
        nanoseconds: t1,
    }
    return t2
}

func std_internal_task_scope_run(scope int64, body func() struct{}) struct{} {
    _goml_runtime_std_task_scope_run(scope, body)
    return struct{}{}
}

func std_internal_task_scope_finish(scope int64) struct{} {
    _goml_runtime_std_task_scope_finish(scope)
    return struct{}{}
}

func _goml_Ref_Option_unit_get(self *_goml_ref_Option__unit) _goml_Option__unit {
    var t0 _goml_Option__unit = ref_get__Option__unit(self)
    return t0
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

func closure_main_1_apply(env closure_env_main_1, ignored _pkg_std__task__CancelToken) int {
    return 42
}

func closure_main_0_apply(env closure_env_main_0, scope _pkg_std__task__Scope) struct{} {
    var t0 closure_env_main_1 = closure_env_main_1{}
    var t1 func(_pkg_std__task__CancelToken) int = func(p0 _pkg_std__task__CancelToken) int {
        return closure_main_1_apply(t0, p0)
    }
    var work _pkg_std__task__Task___isize
    var task _pkg_std__task__Task___isize = std_task_Task_isize_pending()
    var token _pkg_std__task__CancelToken = std_task_Scope_token(scope)
    var t17 _pkg_std__internal__task__ScopeHandle = scope.handle
    var t18 closure_env_std_task_Scope_spawn_0 = closure_env_std_task_Scope_spawn_0{
        task: task,
        token: token,
        body: t1,
    }
    var t19 func() struct{} = func() struct{} {
        return closure_std_task_Scope_spawn_0_apply(t18)
    }
    std_internal_task_spawn(t17, t19)
    work = task
    var t2 <-chan struct{}
    var t15 chan struct{} = work.ready
    var t16 <-chan struct{} = _goml_Channel_unit_receiver(t15)
    t2 = t16
    var ignored_open bool
    select {
    case _, ignored_open = <-t2:
        if ignored_open {}
        var t3 int
        var t6 chan struct{} = work.ready
        _goml_Channel_unit_recv(t6)
        var t8 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = work.result
        var t9 _pkg_Option___Result___isize___std__panic__Panic = _goml_Ref_Option_Result_isize_std_panic_Panic_get(t8)
        switch t9._tag {
        case 0:
            std_panic_raise("task completed without a result")
            panic("unreachable")
        case 1:
            var t11 _pkg_Result___isize___std__panic__Panic = t9._p0
            switch t11.(type) {
            case _pkg_Result___isize___std__panic__Panic_Ok:
                var t12 int = t11.(_pkg_Result___isize___std__panic__Panic_Ok)._0
                t3 = t12
            case _pkg_Result___isize___std__panic__Panic_Err:
                var t13 _pkg_std__panic__Panic = t11.(_pkg_Result___isize___std__panic__Panic_Err)._0
                std_panic_resume(t13)
                panic("unreachable")
            default:
                panic("non-exhaustive match")
            }
        default:
            panic("non-exhaustive match")
        }
        var t4 string = _goml_ToString_isize_to_string(t3)
        _goml_runtime_core_string_println(t4)
        return struct{}{}
    }
}

func closure_main_2_apply(env closure_env_main_2, scope _pkg_std__task__Scope) struct{} {
    var cancel _pkg_std__task__CancelToken
    var t7 _pkg_std__internal__task__ScopeHandle = scope.handle
    var t8 _pkg_std__internal__task__CancelToken = std_internal_task_token(t7)
    var t9 _pkg_std__task__CancelToken = _pkg_std__task__CancelToken{
        value: t8,
    }
    cancel = t9
    var t5 _pkg_std__internal__task__ScopeHandle = scope.handle
    std_internal_task_cancel(t5)
    var t0 <-chan struct{}
    var t3 _pkg_std__internal__task__CancelToken = cancel.value
    var t4 <-chan struct{} = std_internal_task_CancelToken_done(t3)
    t0 = t4
    var ignored_open bool
    select {
    case _, ignored_open = <-t0:
        if ignored_open {}
        var value int = 4
        var t1 string = _goml_ToString_isize_to_string(value)
        _goml_runtime_core_string_println(t1)
        return struct{}{}
    }
}

func closure_std_task_Scope_spawn_0_apply(env closure_env_std_task_Scope_spawn_0) struct{} {
    var task _pkg_std__task__Task___isize = env.task
    var token _pkg_std__task__CancelToken = env.token
    var body func(_pkg_std__task__CancelToken) int = env.body
    var t0 closure_env_std_task_Task_isize_run_0 = closure_env_std_task_Task_isize_run_0{
        body: body,
        token: token,
    }
    var t1 func() int = func() int {
        return closure_std_task_Task_isize_run_0_apply(t0)
    }
    var outcome _pkg_Result___isize___std__panic__Panic = std_panic_catch_T_isize(t1)
    var t2 *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = task.result
    var t3 _pkg_Option___Result___isize___std__panic__Panic = _pkg_Option___Result___isize___std__panic__Panic{
        _p0: outcome,
        _tag: 1,
    }
    _goml_Ref_Option_Result_isize_std_panic_Panic_set(t2, t3)
    var t5 chan struct{} = task.ready
    _goml_Channel_unit_close(t5)
    switch outcome.(type) {
    case _pkg_Result___isize___std__panic__Panic_Err:
        var t7 _pkg_std__panic__Panic = outcome.(_pkg_Result___isize___std__panic__Panic_Err)._0
        std_panic_resume(t7)
        panic("unreachable")
    default:
        return struct{}{}
    }
}

func closure_std_task_run_scope_T_0_apply(env closure_env_std_task_run_scope_T_0) struct{} {
    var result *_goml_ref_Option__unit = env.result
    var body func(_pkg_std__task__Scope) struct{} = env.body
    var handle _pkg_std__internal__task__ScopeHandle = env.handle
    var t0 _pkg_std__task__Scope = _pkg_std__task__Scope{
        handle: handle,
    }
    body(t0)
    var t2 _goml_Option__unit = _goml_Option__unit_Some
    ref_set__Option__unit(result, t2)
    return struct{}{}
}

func closure_std_task_Task_isize_run_0_apply(env closure_env_std_task_Task_isize_run_0) int {
    var body func(_pkg_std__task__CancelToken) int = env.body
    var token _pkg_std__task__CancelToken = env.token
    var t0 int = body(token)
    return t0
}

func closure_std_panic_catch_T_isize_0_apply(env closure_env_std_panic_catch_T_isize_0) struct{} {
    var result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = env.result
    var body func() int = env.body
    var t0 int = body()
    var t1 _pkg_Result___isize___std__panic__Panic = _pkg_Result___isize___std__panic__Panic_Ok{
        _0: t0,
    }
    var t2 _pkg_Option___Result___isize___std__panic__Panic = _pkg_Option___Result___isize___std__panic__Panic{
        _p0: t1,
        _tag: 1,
    }
    ref_set___pkg_Option___Result___isize___std__panic__Panic(result, t2)
    return struct{}{}
}

func closure_std_panic_catch_T_isize_1_apply(env closure_env_std_panic_catch_T_isize_1, message string, stack string, rethrow func() struct{}) struct{} {
    var result *_goml_ref__pkg_Option___Result___isize___std__panic__Panic = env.result
    var t0 _pkg_std__panic__Panic = _pkg_std__panic__Panic{
        message: message,
        stack: stack,
        rethrow: rethrow,
    }
    var t1 _pkg_Result___isize___std__panic__Panic = _pkg_Result___isize___std__panic__Panic_Err{
        _0: t0,
    }
    var t2 _pkg_Option___Result___isize___std__panic__Panic = _pkg_Option___Result___isize___std__panic__Panic{
        _p0: t1,
        _tag: 1,
    }
    ref_set___pkg_Option___Result___isize___std__panic__Panic(result, t2)
    return struct{}{}
}

func main() {
    main0()
}
