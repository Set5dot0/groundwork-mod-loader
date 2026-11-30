#include <stddef.h>
#include <stdint.h>
#include <uchar.h>

#define WIN __attribute__((ms_abi))
#define PRIVATE __attribute__((visibility("hidden")))

typedef struct {
    uint32_t size;
    uint16_t *reserved, *desktop, *title;
    uint32_t x, y, width, height, x_chars, y_chars, fill, flags;
    uint16_t show, reserved_bytes;
    uint8_t *reserved_data;
    void *stdin_handle, *stdout_handle, *stderr_handle;
} StartupInfo;

typedef struct {
    void *process, *thread;
    uint32_t process_id, thread_id;
} ProcessInfo;

_Static_assert(sizeof(char16_t) == 2, "UTF-16");
_Static_assert(sizeof(StartupInfo) == 104 && offsetof(StartupInfo, stdin_handle) == 80, "Win64 STARTUPINFO");
_Static_assert(sizeof(ProcessInfo) == 24 && offsetof(ProcessInfo, process_id) == 16, "Win64 PROCESS_INFORMATION");

typedef uint32_t (WIN *ModuleName)(void *, uint16_t *, uint32_t);
typedef uint32_t (WIN *Wait)(void *, uint32_t);
typedef int (WIN *Close)(void *);
typedef int (WIN *Spawn)(const uint16_t *, uint16_t *, void *, void *, int, uint32_t, void *,
                         const uint16_t *, const StartupInfo *, ProcessInfo *);
extern ModuleName coupe_iat_module_name PRIVATE;
extern Spawn coupe_iat_create_process PRIVATE;
extern Close coupe_iat_close_handle PRIVATE;
extern Wait coupe_iat_wait PRIVATE;

/* Called only from the serialized publisher on a new coupe seat session. */
static void *audio_process;
enum { PATH_CAPACITY = 32768, WAIT_TIMEOUT = 258 };
static uint16_t application_path[PATH_CAPACITY];

void WIN PRIVATE coupe_start_audio_companion(uint32_t pid)
{
    if (!pid) return;
    if (audio_process) {
        if (coupe_iat_wait(audio_process, 0) == WAIT_TIMEOUT) return;
        coupe_iat_close_handle(audio_process);
        audio_process = NULL;
    }
    uint32_t length = coupe_iat_module_name(NULL, application_path, PATH_CAPACITY);
    if (!length || length >= PATH_CAPACITY) return;
    while (length && application_path[length - 1] != '\\' && application_path[length - 1] != '/')
        --length;
    static const char16_t filename[] = u"Orange_Road_Coupe\\Sound\\OrangeCoupeAudio.exe";
    const size_t tail = sizeof(filename) / sizeof(filename[0]);
    if (!length || length + tail > PATH_CAPACITY) return;
    for (size_t i = 0; i < tail; ++i) application_path[length+i] = filename[i];

    /* The absolute application name is a separate Win32 argument. The command
       line contains only a constant program name and the numeric game PID. */
    static const char16_t program[] = u"OrangeCoupeAudio.exe ";
    const size_t prefix = sizeof(program)/sizeof(program[0]) - 1;
    uint16_t arguments[sizeof(program)/sizeof(program[0]) + 10];
    for (size_t i = 0; i < prefix; ++i) arguments[i] = program[i];
    uint16_t reverse[10];
    size_t digits = 0;
    do {
        reverse[digits++] = (uint16_t)('0' + pid % 10);
        pid /= 10;
    } while (pid);
    size_t end = prefix;
    while (digits) arguments[end++] = reverse[--digits];
    arguments[end] = 0;

    StartupInfo start = { .size = sizeof(StartupInfo) };
    ProcessInfo result = {0};
    if (coupe_iat_create_process(application_path, arguments, NULL, NULL, 0, 0, NULL, NULL,
                                 &start, &result)) {
        audio_process = result.process;
        coupe_iat_close_handle(result.thread);
    }
}
