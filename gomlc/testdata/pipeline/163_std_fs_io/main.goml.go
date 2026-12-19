package main

import (
    _goml_errors "errors"
    _goml_io "io"
    _goml_os "os"
    _goml_syscall "syscall"
)

func _goml_runtime_error_kind(err error) int {
    if _goml_os.IsNotExist(err) {
        return 1
    }
    if _goml_os.IsPermission(err) {
        return 2
    }
    if _goml_os.IsExist(err) {
        return 3
    }
    if _goml_os.IsTimeout(err) {
        return 6
    }
    if _goml_errors.Is(err, _goml_syscall.EINVAL) {
        return 4
    }
    if _goml_errors.Is(err, _goml_syscall.ENAMETOOLONG) {
        return 4
    }
    if _goml_errors.Is(err, _goml_syscall.EINTR) {
        return 7
    }
    if _goml_errors.Is(err, _goml_io.ErrUnexpectedEOF) {
        return 8
    }
    if _goml_errors.Is(err, _goml_io.EOF) {
        return 8
    }
    if _goml_errors.Is(err, _goml_io.ErrShortWrite) {
        return 9
    }
    if _goml_errors.Is(err, _goml_syscall.EPIPE) {
        return 10
    }
    if _goml_errors.Is(err, _goml_syscall.EAGAIN) {
        return 11
    }
    return 0
}

func _goml_runtime_error_raw_code(err error) (bool, int) {
    switch host_error := err.(type) {
    case *_goml_os.PathError:
        switch errno := host_error.Err.(type) {
        case _goml_syscall.Errno:
            return true, int(errno)
        }
    case *_goml_os.LinkError:
        switch errno := host_error.Err.(type) {
        case _goml_syscall.Errno:
            return true, int(errno)
        }
    case *_goml_os.SyscallError:
        switch errno := host_error.Err.(type) {
        case _goml_syscall.Errno:
            return true, int(errno)
        }
    }
    return false, 0
}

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

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
}

func _goml_runtime_core_string_to_bytes(s string) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: []byte(s),
    }
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_char_from_uint32(value uint32) _goml_Tuple2_bool_char {
    return _goml_Tuple2_bool_char{
        _0: true,
        _1: rune(value),
    }
}

func _goml_runtime_std_fs_read_bytes_v2(path string) _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string {
    var data []uint8
    var err error
    var has_raw_code bool
    var raw_code int
    data, err = _goml_os.ReadFile(path)
    if err != nil {
        has_raw_code, raw_code = _goml_runtime_error_raw_code(err)
        return _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string{
            _0: false,
            _1: &_goml_vec_uint8{
                items: nil,
            },
            _2: _goml_runtime_error_kind(err),
            _3: has_raw_code,
            _4: raw_code,
            _5: err.Error(),
        }
    }
    return _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string{
        _0: true,
        _1: &_goml_vec_uint8{
            items: data,
        },
        _2: 0,
        _3: false,
        _4: 0,
        _5: "",
    }
}

func _goml_runtime_std_fs_write_bytes_v2(path string, data *_goml_vec_uint8) _goml_Tuple5_bool_int_bool_int_string {
    var has_raw_code bool
    var raw_code int
    var err error = _goml_os.WriteFile(path, data.items, 0644)
    if err != nil {
        has_raw_code, raw_code = _goml_runtime_error_raw_code(err)
        return _goml_Tuple5_bool_int_bool_int_string{
            _0: false,
            _1: _goml_runtime_error_kind(err),
            _2: has_raw_code,
            _3: raw_code,
            _4: err.Error(),
        }
    }
    return _goml_Tuple5_bool_int_bool_int_string{
        _0: true,
        _1: 0,
        _2: false,
        _3: 0,
        _4: "",
    }
}

func _goml_runtime_std_fs_file_exists(path string) bool {
    var err error
    _, err = _goml_os.Stat(path)
    return err == nil
}

func _goml_runtime_std_fs_read_dir_v2(path string) _goml_Tuple6_bool_10Vec_string_int_bool_int_string {
    var entries []_goml_os.DirEntry
    var err error
    var has_raw_code bool
    var raw_code int
    entries, err = _goml_os.ReadDir(path)
    if err != nil {
        has_raw_code, raw_code = _goml_runtime_error_raw_code(err)
        return _goml_Tuple6_bool_10Vec_string_int_bool_int_string{
            _0: false,
            _1: &_goml_vec_string{
                items: nil,
            },
            _2: _goml_runtime_error_kind(err),
            _3: has_raw_code,
            _4: raw_code,
            _5: err.Error(),
        }
    }
    var names []string
    var i int = 0
    for {
        if i >= int(len(entries)) {
            break
        }
        var entry _goml_os.DirEntry = entries[i]
        names = append(names, entry.Name())
        i = i + 1
    }
    return _goml_Tuple6_bool_10Vec_string_int_bool_int_string{
        _0: true,
        _1: &_goml_vec_string{
            items: names,
        },
        _2: 0,
        _3: false,
        _4: 0,
        _5: "",
    }
}

func _goml_runtime_std_io_println(value string) struct{} {
    _goml_os.Stdout.WriteString(value + "\n")
    return struct{}{}
}

type _goml_vec_string struct {
    items []string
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

type _goml_vec_int struct {
    items []int
}

type _goml_vec_uint64 struct {
    items []uint64
}

type _goml_vec__pkg_std__path__slash__Token struct {
    items []_pkg_std__path__slash__Token
}

type _goml_vec_Tuple2_char_char struct {
    items []_goml_Tuple2_char_char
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

type _goml_entry_string__pkg_std__collections__Symbol struct {
    active bool
    key string
    value _pkg_std__collections__Symbol
}

type _goml_map_string__pkg_std__collections__Symbol struct {
    indices map[string]int
    entries []_goml_entry_string__pkg_std__collections__Symbol
    membershipVersion uint64
    len int
}

type _goml_option__pkg_std__collections__Symbol interface {
    is_goml_option__pkg_std__collections__Symbol()
}

type _goml_some__pkg_std__collections__Symbol struct {
    _0 _pkg_std__collections__Symbol
}

func (_ _goml_some__pkg_std__collections__Symbol) is_goml_option__pkg_std__collections__Symbol() {}

type _goml_none__pkg_std__collections__Symbol struct {}

func (_ _goml_none__pkg_std__collections__Symbol) is_goml_option__pkg_std__collections__Symbol() {}

type _goml_Tuple5_bool_int_bool_int_string struct {
    _0 bool
    _1 int
    _2 bool
    _3 int
    _4 string
}

type _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string struct {
    _0 bool
    _1 *_goml_vec_uint8
    _2 int
    _3 bool
    _4 int
    _5 string
}

type _goml_Tuple6_bool_10Vec_string_int_bool_int_string struct {
    _0 bool
    _1 *_goml_vec_string
    _2 int
    _3 bool
    _4 int
    _5 string
}

type _goml_Tuple2_char_int struct {
    _0 rune
    _1 int
}

type _goml_Tuple3_bool_char_int struct {
    _0 bool
    _1 rune
    _2 int
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
}

type _goml_Tuple2_bool_char struct {
    _0 bool
    _1 rune
}

type _goml_Tuple2_char_char struct {
    _0 rune
    _1 rune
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

type _pkg_std__collections__BitSet struct {
    words *_goml_vec_uint64
    len *_goml_ref_int
}

type _pkg_std__collections__Symbol struct {
    index int
}

type _pkg_std__collections__Interner struct {
    symbols *_goml_map_string__pkg_std__collections__Symbol
    values *_goml_vec_string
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

type _pkg_std__path__slash__Pattern struct {
    tokens *_goml_vec__pkg_std__path__slash__Token
}

type _pkg_std__fs__Error struct {
    details _pkg_std__io__ErrorDetails
}

type _pkg_std__fs__Permissions struct {
    mode_value uint32
}

type _pkg_std__fs__Metadata struct {
    mode_value _pkg_std__fs__FileMode
    length_value int64
    modified_unix_nanoseconds_value int64
}

type _pkg_std__fs__DirEntry struct {
    name_value string
    path_value string
    file_type_value _pkg_std__fs__FileType
}

type _pkg_std__fs__DirectoryWork struct {
    remaining *_goml_ref_int
}

type _pkg_std__fs__WalkLimits struct {
    max_depth int
    max_directory_entries int
    max_directories int
    max_work int
}

type _pkg_std__fs__GlobLimits struct {
    max_pattern_chars int
    max_components int
    max_directory_entries int
    max_directories int
    max_match_calls int
    max_matches int
    max_work int
}

type _pkg_std__fs__GlobError struct {
    matches_value *_goml_vec_string
    cause_value _pkg_std__fs__GlobCause
}

type _pkg_std__fs__GlobComponent struct {
    pattern _pkg_std__path__slash__Pattern
    chars int
    literal _goml_Option__string
}

type _pkg_std__fs__ModeFlags struct {
    set_uid bool
    set_gid bool
    sticky bool
    append_only bool
    exclusive bool
    temporary bool
}

type _pkg_std__fs__FileMode struct {
    kind_value _pkg_std__fs__NodeKind
    permissions_value _pkg_std__fs__Permissions
    flags_value _pkg_Option___std__fs__ModeFlags
}

type _pkg_std__fs__SnapshotEntry struct {
    name_value string
    metadata_value _pkg_std__fs__Metadata
}

type _pkg_std__fs__MetadataFormatBuffer struct {
    output _pkg_std__bytes__Bytes
    limit int
    operation string
    name _goml_Option__string
}

type _goml_FnIterator__u8 struct {
    next_fn func() _goml_Option__u8
}

type closure_env_std_fs_read_file_structured_0 struct {
    path string
}

type closure_env_Slice_u8_iter_0 struct {
    index *_goml_ref_int
    len int
    self []uint8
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

type _pkg_std__collections__SequenceError interface {
    is_pkg_std__collections__SequenceError()
}

type _pkg_std__collections__SequenceError_InvalidRange struct {
    _0 int
    _1 int
    _2 int
}

func (_ _pkg_std__collections__SequenceError_InvalidRange) is_pkg_std__collections__SequenceError() {}

type _pkg_std__collections__SequenceError_InvalidCount struct {
    _0 int
}

func (_ _pkg_std__collections__SequenceError_InvalidCount) is_pkg_std__collections__SequenceError() {}

type _pkg_std__collections__SequenceError_LengthOverflow struct {}

func (_ _pkg_std__collections__SequenceError_LengthOverflow) is_pkg_std__collections__SequenceError() {}

type _pkg_std__collections__IndexMapProbe struct {
    _p0 int
    _p1 int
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

const (
    _goml_NotFound _pkg_std__io__ErrorKind = 0
    _goml_PermissionDenied _pkg_std__io__ErrorKind = 1
    _goml_AlreadyExists _pkg_std__io__ErrorKind = 2
    _goml_InvalidInput _pkg_std__io__ErrorKind = 3
    _goml_InvalidData _pkg_std__io__ErrorKind = 4
    _goml_TimedOut _pkg_std__io__ErrorKind = 5
    _goml_Interrupted _pkg_std__io__ErrorKind = 6
    _goml_UnexpectedEof _pkg_std__io__ErrorKind = 7
    _goml_WriteZero _pkg_std__io__ErrorKind = 8
    _goml_BrokenPipe _pkg_std__io__ErrorKind = 9
    _goml_WouldBlock _pkg_std__io__ErrorKind = 10
    _goml_Unsupported _pkg_std__io__ErrorKind = 11
    _pkg_std__io__ErrorKind_Other _pkg_std__io__ErrorKind = 12
)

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

type _pkg_std__path__slash__MatchError struct {
    _p0 int
    _tag uint8
}

type _pkg_std__path__slash__Token struct {
    _p1 *_goml_vec_Tuple2_char_char
    _p0 rune
    _p2 bool
    _tag uint8
}

type _pkg_std__fs__FileType uint8

type _pkg_std__fs__WalkControl uint8

type _pkg_std__fs__GlobCause interface {
    is_pkg_std__fs__GlobCause()
}

type _goml_FileSystem struct {
    _0 _pkg_std__fs__Error
}

func (_ _goml_FileSystem) is_pkg_std__fs__GlobCause() {}

type _goml_Pattern struct {
    _0 int
    _1 _pkg_std__path__slash__MatchError
}

func (_ _goml_Pattern) is_pkg_std__fs__GlobCause() {}

type _pkg_std__fs__NodeKind uint8

type _pkg_Result___unit___std__fs__Error interface {
    is_pkg_Result___unit___std__fs__Error()
}

type _pkg_Result___unit___std__fs__Error_Ok struct {
    _0 struct{}
}

func (_ _pkg_Result___unit___std__fs__Error_Ok) is_pkg_Result___unit___std__fs__Error() {}

type _pkg_Result___unit___std__fs__Error_Err struct {
    _0 _pkg_std__fs__Error
}

func (_ _pkg_Result___unit___std__fs__Error_Err) is_pkg_Result___unit___std__fs__Error() {}

type _pkg_Result___string___std__fs__Error interface {
    is_pkg_Result___string___std__fs__Error()
}

type _pkg_Result___string___std__fs__Error_Ok struct {
    _0 string
}

func (_ _pkg_Result___string___std__fs__Error_Ok) is_pkg_Result___string___std__fs__Error() {}

type _pkg_Result___string___std__fs__Error_Err struct {
    _0 _pkg_std__fs__Error
}

func (_ _pkg_Result___string___std__fs__Error_Err) is_pkg_Result___string___std__fs__Error() {}

type _pkg_Result___Vec_of_string_end___std__fs__Error interface {
    is_pkg_Result___Vec_of_string_end___std__fs__Error()
}

type _pkg_Result___Vec_of_string_end___std__fs__Error_Ok struct {
    _0 *_goml_vec_string
}

func (_ _pkg_Result___Vec_of_string_end___std__fs__Error_Ok) is_pkg_Result___Vec_of_string_end___std__fs__Error() {}

type _pkg_Result___Vec_of_string_end___std__fs__Error_Err struct {
    _0 _pkg_std__fs__Error
}

func (_ _pkg_Result___Vec_of_string_end___std__fs__Error_Err) is_pkg_Result___Vec_of_string_end___std__fs__Error() {}

type _pkg_Result___std__bytes__Bytes___std__fs__Error interface {
    is_pkg_Result___std__bytes__Bytes___std__fs__Error()
}

type _pkg_Result___std__bytes__Bytes___std__fs__Error_Ok struct {
    _0 _pkg_std__bytes__Bytes
}

func (_ _pkg_Result___std__bytes__Bytes___std__fs__Error_Ok) is_pkg_Result___std__bytes__Bytes___std__fs__Error() {}

type _pkg_Result___std__bytes__Bytes___std__fs__Error_Err struct {
    _0 _pkg_std__fs__Error
}

func (_ _pkg_Result___std__bytes__Bytes___std__fs__Error_Err) is_pkg_Result___std__bytes__Bytes___std__fs__Error() {}

type _pkg_Result___string___std__utf8__Utf8Error struct {
    _p1 _pkg_std__utf8__Utf8Error
    _p0 string
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Option__tuple_char_and_isize struct {
    _p0 _goml_Tuple2_char_int
    _tag uint8
}

type _pkg_Result___unit___std__utf8__Utf8Error struct {
    _p0 _pkg_std__utf8__Utf8Error
    _tag uint8
}

type _goml_Option__u8 uint16

type _goml_Option__char uint64

type _goml_Option__tuple_isize_and_isize struct {
    _p0 _goml_Tuple2_int_int
    _tag uint8
}

type _pkg_Option___std__utf8__Utf8Error struct {
    _p0 _pkg_std__utf8__Utf8Error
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

type _pkg_Option___std__fs__ModeFlags struct {
    _p0 _pkg_std__fs__ModeFlags
    _tag uint8
}

const (
    _pkg_std__utf8__REPLACEMENT rune = 65533
)

func main0() struct{} {
    var path_2 string = "goml-std-test.txt"
    var content string = "std-ok"
    var t27 _pkg_std__bytes__Bytes = std_bytes_Bytes_from_string(content)
    std_fs_write_bytes_structured(path_2, t27)
    var t1 _pkg_Result___string___std__fs__Error = std_fs_read_file_structured("goml-std-test.txt")
    var t2 string
    switch t1.(type) {
    case _pkg_Result___string___std__fs__Error_Ok:
        var t23 string = t1.(_pkg_Result___string___std__fs__Error_Ok)._0
        t2 = t23
    case _pkg_Result___string___std__fs__Error_Err:
        var t24 _pkg_std__fs__Error = t1.(_pkg_Result___string___std__fs__Error_Err)._0
        var t25 string = _goml_ToString_std_fs_Error_to_string(&t24)
        var t26 string = "err " + t25
        t2 = t26
    default:
        panic("non-exhaustive match")
    }
    var t21 string = _goml_ToString_string_to_string(t2)
    std_internal_host_println(t21)
    var t3 bool
    var path_1 string = "goml-std-test.txt"
    var t20 bool = std_internal_host_file_exists(path_1)
    t3 = t20
    var t4 string
    var t19 string = _goml_runtime_core_bool_to_string(t3)
    t4 = t19
    var t17 string = _goml_ToString_string_to_string(t4)
    std_internal_host_println(t17)
    var t5 _pkg_Result___Vec_of_string_end___std__fs__Error
    var path string = "."
    var t16 _pkg_Result___Vec_of_string_end___std__fs__Error = std_fs_read_dir_names_structured(path)
    t5 = t16
    var t6 string
    switch t5.(type) {
    case _pkg_Result___Vec_of_string_end___std__fs__Error_Ok:
        var t9 *_goml_vec_string = t5.(_pkg_Result___Vec_of_string_end___std__fs__Error_Ok)._0
        var t10 int = _goml_Vec_string_len(t9)
        var t11 bool = t10 > 0
        var t12 string = _goml_ToString_bool_to_string(t11)
        t6 = t12
    case _pkg_Result___Vec_of_string_end___std__fs__Error_Err:
        var t13 _pkg_std__fs__Error = t5.(_pkg_Result___Vec_of_string_end___std__fs__Error_Err)._0
        var t14 string = _goml_ToString_std_fs_Error_to_string(&t13)
        var t15 string = "err " + t14
        t6 = t15
    default:
        panic("non-exhaustive match")
    }
    var t7 string = _goml_ToString_string_to_string(t6)
    std_internal_host_println(t7)
    return struct{}{}
}

func std_fs_read_file_structured(path string) _pkg_Result___string___std__fs__Error {
    var t0 _pkg_Result___std__bytes__Bytes___std__fs__Error = std_fs_read_bytes_structured(path)
    switch t0.(type) {
    case _pkg_Result___std__bytes__Bytes___std__fs__Error_Ok:
        var t1 _pkg_std__bytes__Bytes = t0.(_pkg_Result___std__bytes__Bytes___std__fs__Error_Ok)._0
        var t2 _pkg_Result___string___std__utf8__Utf8Error
        var t10 *_goml_vec_uint8 = std_bytes_Bytes_to_vec(t1)
        var t11 _pkg_Result___string___std__utf8__Utf8Error = std_utf8_decode(t10)
        t2 = t11
        var t3 closure_env_std_fs_read_file_structured_0 = closure_env_std_fs_read_file_structured_0{
            path: path,
        }
        var t4 func(_pkg_std__utf8__Utf8Error) _pkg_std__fs__Error = func(p0 _pkg_std__utf8__Utf8Error) _pkg_std__fs__Error {
            return closure_std_fs_read_file_structured_0_apply(t3, p0)
        }
        switch t2._tag {
        case 0:
            var t5 string = t2._p0
            var t6 _pkg_Result___string___std__fs__Error = _pkg_Result___string___std__fs__Error_Ok{
                _0: t5,
            }
            return t6
        case 1:
            var t7 _pkg_std__utf8__Utf8Error = t2._p1
            var t8 _pkg_std__fs__Error = t4(t7)
            var t9 _pkg_Result___string___std__fs__Error = _pkg_Result___string___std__fs__Error_Err{
                _0: t8,
            }
            return t9
        default:
            panic("non-exhaustive match")
        }
    case _pkg_Result___std__bytes__Bytes___std__fs__Error_Err:
        var t12 _pkg_std__fs__Error = t0.(_pkg_Result___std__bytes__Bytes___std__fs__Error_Err)._0
        var t13 _pkg_Result___string___std__fs__Error = _pkg_Result___string___std__fs__Error_Err{
            _0: t12,
        }
        return t13
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func std_fs_write_bytes_structured(path string, data _pkg_std__bytes__Bytes) _pkg_Result___unit___std__fs__Error {
    var t0 *_goml_vec_uint8
    var t16 *_goml_vec_uint8 = data.values
    t0 = t16
    var t1 _goml_Tuple5_bool_int_bool_int_string
    var t15 _goml_Tuple5_bool_int_bool_int_string = _goml_runtime_std_fs_write_bytes_v2(path, t0)
    t1 = t15
    var t2 bool = t1._0
    var t3 int = t1._1
    var t4 bool = t1._2
    var t5 int = t1._3
    var t6 string = t1._4
    if t2 {
        var t7 _pkg_Result___unit___std__fs__Error = _pkg_Result___unit___std__fs__Error_Ok{
            _0: struct{}{},
        }
        return t7
    } else {
        var t8 _pkg_std__fs__Error
        var operation string = "write file"
        var t10 _pkg_std__io__ErrorKind = std_io_kind_from_code(t3)
        var t11 _goml_Option__string = _goml_Option__string{
            _p0: path,
            _tag: 1,
        }
        var t12 _goml_Option__isize
        if t4 {
            var t14 _goml_Option__isize = _goml_Option__isize{
                _p0: t5,
                _tag: 1,
            }
            t12 = t14
        } else {
            t12 = _goml_Option__isize{
                _tag: 0,
            }
        }
        var t13 _pkg_std__fs__Error = std_fs_Error_new(t10, operation, t11, t12, t6)
        t8 = t13
        var t9 _pkg_Result___unit___std__fs__Error = _pkg_Result___unit___std__fs__Error_Err{
            _0: t8,
        }
        return t9
    }
}

func std_bytes_Bytes_from_string(value string) _pkg_std__bytes__Bytes {
    var t0 *_goml_vec_uint8
    var t2 *_goml_vec_uint8 = _goml_runtime_core_string_to_bytes(value)
    t0 = t2
    var t1 _pkg_std__bytes__Bytes = _pkg_std__bytes__Bytes{
        values: t0,
    }
    return t1
}

func std_internal_host_println(value string) struct{} {
    _goml_runtime_std_io_println(value)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_std_fs_Error_to_string(self *_pkg_std__fs__Error) string {
    var t0 *_pkg_std__io__ErrorDetails = &(*self).details
    var t1 _goml_Option__string = (*t0).context_value
    switch t1._tag {
    case 0:
        var t2 string = (*t0).operation_value
        var t3 string = t2 + ": "
        var t4 string = (*t0).message_value
        var t5 string = t3 + t4
        return t5
    case 1:
        var t6 string = t1._p0
        var t7 string = (*t0).operation_value
        var t8 string = t7 + " "
        var t9 string = t8 + t6
        var t10 string = t9 + ": "
        var t11 string = (*t0).message_value
        var t12 string = t10 + t11
        return t12
    default:
        panic("non-exhaustive match")
    }
}

func std_fs_read_bytes_structured(path string) _pkg_Result___std__bytes__Bytes___std__fs__Error {
    var t0 _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string
    var t17 _goml_Tuple6_bool_9Vec_uint8_int_bool_int_string = _goml_runtime_std_fs_read_bytes_v2(path)
    t0 = t17
    var t1 bool = t0._0
    var t2 *_goml_vec_uint8 = t0._1
    var t3 int = t0._2
    var t4 bool = t0._3
    var t5 int = t0._4
    var t6 string = t0._5
    if t1 {
        var t7 _pkg_std__bytes__Bytes
        var t9 _pkg_std__bytes__Bytes = _pkg_std__bytes__Bytes{
            values: t2,
        }
        t7 = t9
        var t8 _pkg_Result___std__bytes__Bytes___std__fs__Error = _pkg_Result___std__bytes__Bytes___std__fs__Error_Ok{
            _0: t7,
        }
        return t8
    } else {
        var t10 _pkg_std__fs__Error
        var operation string = "read file"
        var t12 _pkg_std__io__ErrorKind = std_io_kind_from_code(t3)
        var t13 _goml_Option__string = _goml_Option__string{
            _p0: path,
            _tag: 1,
        }
        var t14 _goml_Option__isize
        if t4 {
            var t16 _goml_Option__isize = _goml_Option__isize{
                _p0: t5,
                _tag: 1,
            }
            t14 = t16
        } else {
            t14 = _goml_Option__isize{
                _tag: 0,
            }
        }
        var t15 _pkg_std__fs__Error = std_fs_Error_new(t12, operation, t13, t14, t6)
        t10 = t15
        var t11 _pkg_Result___std__bytes__Bytes___std__fs__Error = _pkg_Result___std__bytes__Bytes___std__fs__Error_Err{
            _0: t10,
        }
        return t11
    }
}

func std_fs_Error_new(kind _pkg_std__io__ErrorKind, operation string, path _goml_Option__string, raw_os_code _goml_Option__isize, message string) _pkg_std__fs__Error {
    var t0 _pkg_std__io__ErrorDetails
    var t2 _pkg_std__io__ErrorDetails = _pkg_std__io__ErrorDetails{
        kind_value: kind,
        operation_value: operation,
        context_value: path,
        raw_os_code_value: raw_os_code,
        message_value: message,
    }
    t0 = t2
    var t1 _pkg_std__fs__Error = _pkg_std__fs__Error{
        details: t0,
    }
    return t1
}

func std_internal_host_file_exists(path string) bool {
    var t0 bool = _goml_runtime_std_fs_file_exists(path)
    return t0
}

func _goml_Vec_string_len(self *_goml_vec_string) int {
    var t0 int = vec_len__string(self)
    return t0
}

func std_fs_read_dir_names_structured(path string) _pkg_Result___Vec_of_string_end___std__fs__Error {
    var t0 _goml_Tuple6_bool_10Vec_string_int_bool_int_string
    var t21 _goml_Tuple6_bool_10Vec_string_int_bool_int_string = _goml_runtime_std_fs_read_dir_v2(path)
    t0 = t21
    var t1 bool = t0._0
    var t2 *_goml_vec_string = t0._1
    var t3 int = t0._2
    var t4 bool = t0._3
    var t5 int = t0._4
    var t6 string = t0._5
    var t7 bool = !t1
    Shared_k0:
    for {
        if t7 {
            var t14 _pkg_std__fs__Error
            var operation string = "read directory"
            var t16 _pkg_std__io__ErrorKind = std_io_kind_from_code(t3)
            var t17 _goml_Option__string = _goml_Option__string{
                _p0: path,
                _tag: 1,
            }
            var t18 _goml_Option__isize
            if t4 {
                var t20 _goml_Option__isize = _goml_Option__isize{
                    _p0: t5,
                    _tag: 1,
                }
                t18 = t20
            } else {
                t18 = _goml_Option__isize{
                    _tag: 0,
                }
            }
            var t19 _pkg_std__fs__Error = std_fs_Error_new(t16, operation, t17, t18, t6)
            t14 = t19
            var t15 _pkg_Result___Vec_of_string_end___std__fs__Error = _pkg_Result___Vec_of_string_end___std__fs__Error_Err{
                _0: t14,
            }
            return t15
        } else {
            break Shared_k0
        }
    }
    var for_limit int = vec_len__string(t2)
    var for_index int = 0
    Loop_loop0:
    for {
        var t9 bool = for_index < for_limit
        if t9 {
            var for_item string = vec_get__string(t2, for_index)
            var t10 int = for_index + 1
            for_index = t10
            var t11 _pkg_Result___unit___std__fs__Error = std_fs_validate_host_path(for_item, "read directory", path)
            switch t11.(type) {
            case _pkg_Result___unit___std__fs__Error_Ok:
            case _pkg_Result___unit___std__fs__Error_Err:
                var t12 _pkg_std__fs__Error = t11.(_pkg_Result___unit___std__fs__Error_Err)._0
                var t13 _pkg_Result___Vec_of_string_end___std__fs__Error = _pkg_Result___Vec_of_string_end___std__fs__Error_Err{
                    _0: t12,
                }
                return t13
            default:
                panic("non-exhaustive match")
            }
            continue
        } else {
            break Loop_loop0
        }
    }
    var t8 _pkg_Result___Vec_of_string_end___std__fs__Error = _pkg_Result___Vec_of_string_end___std__fs__Error_Ok{
        _0: t2,
    }
    return t8
}

func std_bytes_Bytes_to_vec(self _pkg_std__bytes__Bytes) *_goml_vec_uint8 {
    var t0 *_goml_vec_uint8 = self.values
    return t0
}

func std_utf8_decode(bytes *_goml_vec_uint8) _pkg_Result___string___std__utf8__Utf8Error {
    var t0 []uint8
    var t2 int = _goml_Vec_u8_len(bytes)
    var t3 []uint8 = func(p0 *_goml_vec_uint8, p1 int, p2 int) []uint8 {
        var view []uint8 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(bytes, 0, t2)
    t0 = t3
    var t1 _pkg_Result___string___std__utf8__Utf8Error = std_utf8_decode_slice(t0)
    return t1
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func std_io_ErrorDetails_new(kind _pkg_std__io__ErrorKind, operation string, context _goml_Option__string, raw_os_code _goml_Option__isize, message string) _pkg_std__io__ErrorDetails {
    var t0 _pkg_std__io__ErrorDetails = _pkg_std__io__ErrorDetails{
        kind_value: kind,
        operation_value: operation,
        context_value: context,
        raw_os_code_value: raw_os_code,
        message_value: message,
    }
    return t0
}

func std_fs_validate_host_path(value string, operation string, requested string) _pkg_Result___unit___std__fs__Error {
    var offset int = 0
    Loop_loop0:
    for {
        var t1 int
        var t17 int = _goml_runtime_core_string_len(value)
        t1 = t17
        var t2 bool = offset < t1
        if t2 {
            var t3 _goml_Tuple2_char_int
            var t12 _goml_Tuple3_bool_char_int = string_decode_utf8_at(value, offset)
            var t13 bool = t12._0
            var t14 rune = t12._1
            var t15 int = t12._2
            Shared_commute_arm0:
            for {
                Shared_commute_default0:
                for {
                    if t13 {
                        var t16 _goml_Tuple2_char_int = _goml_Tuple2_char_int{
                            _0: t14,
                            _1: t15,
                        }
                        t3 = t16
                        break Shared_commute_arm0
                    } else {
                        break Shared_commute_default0
                    }
                }
                var t7 _goml_Option__string = _goml_Option__string{
                    _p0: requested,
                    _tag: 1,
                }
                var t8 _pkg_std__fs__Error
                var message string = "filesystem path is not valid UTF-8"
                var t10 _pkg_std__io__ErrorDetails = std_io_ErrorDetails_new(_goml_InvalidData, operation, t7, _goml_Option__isize{
                    _tag: 0,
                }, message)
                var t11 _pkg_std__fs__Error = _pkg_std__fs__Error{
                    details: t10,
                }
                t8 = t11
                var t9 _pkg_Result___unit___std__fs__Error = _pkg_Result___unit___std__fs__Error_Err{
                    _0: t8,
                }
                return t9
            }
            var t4 int = t3._1
            var compound_old int = offset
            var t5 int = compound_old + t4
            offset = t5
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 _pkg_Result___unit___std__fs__Error = _pkg_Result___unit___std__fs__Error_Ok{
        _0: struct{}{},
    }
    return t0
}

func std_io_kind_from_code(code int) _pkg_std__io__ErrorKind {
    switch code {
    case 1:
        return _goml_NotFound
    case 2:
        return _goml_PermissionDenied
    case 3:
        return _goml_AlreadyExists
    case 4:
        return _goml_InvalidInput
    case 5:
        return _goml_InvalidData
    case 6:
        return _goml_TimedOut
    case 7:
        return _goml_Interrupted
    case 8:
        return _goml_UnexpectedEof
    case 9:
        return _goml_WriteZero
    case 10:
        return _goml_BrokenPipe
    case 11:
        return _goml_WouldBlock
    case 12:
        return _goml_Unsupported
    default:
        return _pkg_std__io__ErrorKind_Other
    }
}

func std_utf8_decode_slice(bytes []uint8) _pkg_Result___string___std__utf8__Utf8Error {
    var t0 _pkg_Result___unit___std__utf8__Utf8Error = std_utf8_validate(bytes)
    switch t0._tag {
    case 0:
    case 1:
        var t8 _pkg_std__utf8__Utf8Error = t0._p0
        var t9 _pkg_Result___string___std__utf8__Utf8Error = _pkg_Result___string___std__utf8__Utf8Error{
            _p1: t8,
            _tag: 1,
        }
        return t9
    default:
        panic("non-exhaustive match")
    }
    var values *_goml_vec_uint8 = _goml_Slice_u8_to_vec(bytes)
    var t1 _goml_Tuple2_bool_string = string_from_utf8(values)
    var t2 bool = t1._0
    var t3 string = t1._1
    if t2 {
        var t4 _pkg_Result___string___std__utf8__Utf8Error = _pkg_Result___string___std__utf8__Utf8Error{
            _p0: t3,
            _tag: 0,
        }
        return t4
    } else {
        var t5 _pkg_std__utf8__Utf8Error
        var valid_up_to int = 0
        var t7 _pkg_std__utf8__Utf8Error = _pkg_std__utf8__Utf8Error{
            valid_up_to_value: valid_up_to,
            error_length_value: _goml_Option__isize{
                _tag: 0,
            },
        }
        t5 = t7
        var t6 _pkg_Result___string___std__utf8__Utf8Error = _pkg_Result___string___std__utf8__Utf8Error{
            _p1: t5,
            _tag: 1,
        }
        return t6
    }
}

func string_byte_len(self string) int {
    var t0 int = _goml_runtime_core_string_len(self)
    return t0
}

func std_utf8_validate(bytes []uint8) _pkg_Result___unit___std__utf8__Utf8Error {
    var index int = 0
    Loop_loop0:
    for {
        var t1 int
        var t18 int = len(bytes)
        t1 = t18
        var t2 bool = index < t1
        if t2 {
            var t3 int
            var t17 int = len(bytes)
            t3 = t17
            var t4 []uint8
            var t16 []uint8 = func(p0 []uint8, p1 int, p2 int) []uint8 {
                var view []uint8 = p0[p1:p2]
                if p2 > len(p0) {
                    panic("slice bounds out of range")
                }
                return view
            }(bytes, index, t3)
            t4 = t16
            var t5 _pkg_std__utf8__Prefix = std_utf8_prefix(t4)
            switch t5._tag {
            case 0:
                var t6 int = t5._p1
                var compound_old int = index
                var t7 int = compound_old + t6
                index = t7
                continue
            case 1:
                var t9 _goml_Option__isize = _goml_Option__isize{
                    _p0: 1,
                    _tag: 1,
                }
                var t10 _pkg_std__utf8__Utf8Error
                var t12 _pkg_std__utf8__Utf8Error = _pkg_std__utf8__Utf8Error{
                    valid_up_to_value: index,
                    error_length_value: t9,
                }
                t10 = t12
                var t11 _pkg_Result___unit___std__utf8__Utf8Error = _pkg_Result___unit___std__utf8__Utf8Error{
                    _p0: t10,
                    _tag: 1,
                }
                return t11
            case 2:
                var t13 _pkg_std__utf8__Utf8Error
                var t15 _pkg_std__utf8__Utf8Error = _pkg_std__utf8__Utf8Error{
                    valid_up_to_value: index,
                    error_length_value: _goml_Option__isize{
                        _tag: 0,
                    },
                }
                t13 = t15
                var t14 _pkg_Result___unit___std__utf8__Utf8Error = _pkg_Result___unit___std__utf8__Utf8Error{
                    _p0: t13,
                    _tag: 1,
                }
                return t14
            default:
                panic("non-exhaustive match")
            }
        } else {
            break Loop_loop0
        }
    }
    var t0 _pkg_Result___unit___std__utf8__Utf8Error = _pkg_Result___unit___std__utf8__Utf8Error{
        _tag: 0,
    }
    return t0
}

func _goml_Slice_u8_to_vec(self []uint8) *_goml_vec_uint8 {
    var t0 int
    var t7 int = len(self)
    t0 = t7
    var result *_goml_vec_uint8
    var t6 *_goml_vec_uint8 = vec_with_capacity__uint8(t0)
    result = t6
    var for_iter _goml_FnIterator__u8
    var t5 _goml_FnIterator__u8 = _goml_Slice_u8_iter(self)
    for_iter = t5
    Loop_loop0:
    for {
        var for_next _goml_Option__u8
        var t3 func() _goml_Option__u8 = for_iter.next_fn
        var t4 _goml_Option__u8 = t3()
        for_next = t4
        switch for_next != _goml_Option__u8(0) {
        case false:
            break Loop_loop0
        case true:
            var t1 uint8 = uint8(uint16(for_next) - 1)
            vec_push__uint8(result, t1)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return result
}

func string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t1 string = t0._1
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t11 int = _goml_runtime_core_string_len(t1)
        t3 = t11
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_Tuple3_bool_char_int = string_decode_utf8_at(t1, index)
            var t6 bool = t5._0
            var t7 int = t5._2
            if t6 {
                var compound_old int = index
                var t8 int = compound_old + t7
                index = t8
                continue
            } else {
                var t10 _goml_Tuple2_bool_string = _goml_Tuple2_bool_string{
                    _0: false,
                    _1: "",
                }
                return t10
            }
        } else {
            break Loop_loop0
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_Tuple2_bool_string{
        _0: true,
        _1: t1,
    }
    return t2
}

func _goml_Vec_u8_len(self *_goml_vec_uint8) int {
    var t0 int = vec_len__uint8(self)
    return t0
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

func std_utf8_prefix(input []uint8) _pkg_std__utf8__Prefix {
    var t0 int
    var t52 int = len(input)
    t0 = t52
    var t1 bool = t0 == 0
    if t1 {
        return _pkg_std__utf8__Prefix{
            _tag: 2,
        }
    } else {}
    var first uint8 = input[0]
    var t2 bool = first < 128
    if t2 {
        var t46 uint32 = uint32(uint8(first))
        var t47 _goml_Option__char
        var t51 _goml_Option__char = __goml_builtin_char_from_uint32(t46)
        t47 = t51
        var t48 rune
        switch t47 != _goml_Option__char(0) {
        case false:
            t48 = _pkg_std__utf8__REPLACEMENT
        case true:
            var t50 rune = rune(uint64(t47) - 1)
            t48 = t50
        default:
            panic("non-exhaustive match")
        }
        var t49 _pkg_std__utf8__Prefix = _pkg_std__utf8__Prefix{
            _p0: t48,
            _p1: 1,
            _tag: 0,
        }
        return t49
    } else {}
    var t3 bool = first >= 194
    var t4 bool
    if t3 {
        var t45 bool = first <= 223
        t4 = t45
    } else {
        t4 = false
    }
    var t5 int
    if t4 {
        t5 = 2
    } else {
        var t39 bool = first >= 224
        var t40 bool
        if t39 {
            var t44 bool = first <= 239
            t40 = t44
        } else {
            t40 = false
        }
        if t40 {
            t5 = 3
        } else {
            var t41 bool = first >= 240
            var t42 bool
            if t41 {
                var t43 bool = first <= 244
                t42 = t43
            } else {
                t42 = false
            }
            if t42 {
                t5 = 4
            } else {
                return _pkg_std__utf8__Prefix{
                    _tag: 1,
                }
            }
        }
    }
    var t6 uint32 = uint32(uint8(first))
    var t7 uint32 = 127 >> t5
    var value uint32 = t6 & t7
    var for_index int = 1
    var t13 bool = first == 224
    var t14 bool = first == 244
    var t15 bool = first == 240
    var t16 bool = first == 237
    Loop_loop0:
    for {
        var t17 bool = for_index < t5
        if t17 {
            var for_item int = for_index
            var t18 int = for_index + 1
            for_index = t18
            var t19 int
            var t38 int = len(input)
            t19 = t38
            var t20 bool = for_item >= t19
            if t20 {
                return _pkg_std__utf8__Prefix{
                    _tag: 2,
                }
            } else {}
            var next uint8 = input[for_item]
            var t21 bool
            var t36 bool = next >= 128
            if t36 {
                var t37 bool = next <= 191
                t21 = t37
            } else {
                t21 = false
            }
            var t22 bool = !t21
            if t22 {
                return _pkg_std__utf8__Prefix{
                    _tag: 1,
                }
            } else {}
            var t23 bool = for_item == 1
            var t24 bool
            if t23 {
                var t29 bool
                if t13 {
                    var t35 bool = next < 160
                    t29 = t35
                } else {
                    t29 = false
                }
                var t30 bool
                if t29 {
                    t30 = true
                } else {
                    if t16 {
                        var t34 bool = next > 159
                        t30 = t34
                    } else {
                        t30 = false
                    }
                }
                var t31 bool
                if t30 {
                    t31 = true
                } else {
                    if t15 {
                        var t33 bool = next < 144
                        t31 = t33
                    } else {
                        t31 = false
                    }
                }
                if t31 {
                    t24 = true
                } else {
                    if t14 {
                        var t32 bool = next > 143
                        t24 = t32
                    } else {
                        t24 = false
                    }
                }
            } else {
                t24 = false
            }
            if t24 {
                return _pkg_std__utf8__Prefix{
                    _tag: 1,
                }
            } else {}
            var t25 uint32 = value << 6
            var t26 uint8 = next & 63
            var t27 uint32 = uint32(uint8(t26))
            var t28 uint32 = t25 | t27
            value = t28
            continue
        } else {
            break Loop_loop0
        }
    }
    var t8 _goml_Option__char
    var t12 _goml_Option__char = __goml_builtin_char_from_uint32(value)
    t8 = t12
    var t9 rune
    switch t8 != _goml_Option__char(0) {
    case false:
        t9 = _pkg_std__utf8__REPLACEMENT
    case true:
        var t11 rune = rune(uint64(t8) - 1)
        t9 = t11
    default:
        panic("non-exhaustive match")
    }
    var t10 _pkg_std__utf8__Prefix = _pkg_std__utf8__Prefix{
        _p0: t9,
        _p1: t5,
        _tag: 0,
    }
    return t10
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

func _goml_Slice_u8_iter(self []uint8) _goml_FnIterator__u8 {
    var index *_goml_ref_int = ref__int(0)
    var len_ int
    var t3 int = len(self)
    len_ = t3
    var t0 closure_env_Slice_u8_iter_0 = closure_env_Slice_u8_iter_0{
        index: index,
        len: len_,
        self: self,
    }
    var t1 func() _goml_Option__u8 = func() _goml_Option__u8 {
        return closure_Slice_u8_iter_0_apply(t0)
    }
    var t2 _goml_FnIterator__u8 = _goml_FnIterator__u8{
        next_fn: t1,
    }
    return t2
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

func closure_std_fs_read_file_structured_0_apply(env closure_env_std_fs_read_file_structured_0, error_ _pkg_std__utf8__Utf8Error) _pkg_std__fs__Error {
    var path string = env.path
    var t0 _goml_Option__string = _goml_Option__string{
        _p0: path,
        _tag: 1,
    }
    var t1 string
    var t4 string = "" + "invalid UTF-8 at byte "
    var t5 int = error_.valid_up_to_value
    var t6 string = _goml_ToString_isize_to_string(t5)
    var t7 string = t4 + t6
    t1 = t7
    var operation string = "read file"
    var t2 _pkg_std__io__ErrorDetails = std_io_ErrorDetails_new(_goml_InvalidData, operation, t0, _goml_Option__isize{
        _tag: 0,
    }, t1)
    var t3 _pkg_std__fs__Error = _pkg_std__fs__Error{
        details: t2,
    }
    return t3
}

func closure_Slice_u8_iter_0_apply(env closure_env_Slice_u8_iter_0) _goml_Option__u8 {
    var index *_goml_ref_int = env.index
    var len_ int = env.len
    var self []uint8 = env.self
    var current int = ref_get__int(index)
    var t0 bool = current < len_
    if t0 {
        var value uint8
        var t3 uint8 = self[current]
        value = t3
        var t1 int = current + 1
        ref_set__int(index, t1)
        var t2 _goml_Option__u8 = _goml_Option__u8(uint16(uint8(value)) + 1)
        return t2
    } else {
        return _goml_Option__u8(0)
    }
}

func main() {
    main0()
}
