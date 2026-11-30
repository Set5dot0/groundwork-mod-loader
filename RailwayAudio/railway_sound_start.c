#include <stddef.h>
#include <stdint.h>
#include <uchar.h>

#define WIN __attribute__((ms_abi))
#define HIDDEN __attribute__((visibility("hidden")))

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
_Static_assert(sizeof(StartupInfo) == 104 && offsetof(StartupInfo, stdin_handle) == 80,
               "Win64 STARTUPINFO");
_Static_assert(sizeof(ProcessInfo) == 24, "Win64 PROCESS_INFORMATION");

typedef uint32_t (WIN *ModuleName)(void *, uint16_t *, uint32_t);
typedef uint32_t (WIN *CurrentPID)(void);
typedef int (WIN *Close)(void *);
typedef int (WIN *Spawn)(const uint16_t *, uint16_t *, void *, void *, int, uint32_t,
                         void *, const uint16_t *, const StartupInfo *, ProcessInfo *);

extern ModuleName railway_audio_iat_module_name HIDDEN;
extern CurrentPID railway_audio_iat_current_pid HIDDEN;
extern Spawn railway_audio_iat_create_process HIDDEN;
extern Close railway_audio_iat_close_handle HIDDEN;
extern volatile uint32_t railway_audio_telemetry_flags HIDDEN;
extern void train_sound_camera(const float camera[16], float height, int mounted) HIDDEN;

enum { PATH_CAPACITY = 32768, TRAIN_SOUND_ACTIVE = 1, CREATE_NO_WINDOW = 0x08000000 };
static uint32_t attempted;
static uint16_t application_path[PATH_CAPACITY];

/* The camera publisher uses the System V ABI in all four supported profiles. */
void HIDDEN railway_sound_camera_auto(const float camera[16], float height, int mounted)
{
    train_sound_camera(camera, height, mounted);
    if (!(__atomic_load_n(&railway_audio_telemetry_flags, __ATOMIC_ACQUIRE) & TRAIN_SOUND_ACTIVE) ||
        __atomic_load_n(&attempted, __ATOMIC_RELAXED) ||
        __atomic_exchange_n(&attempted, 1, __ATOMIC_ACQ_REL))
        return;

    uint32_t pid = railway_audio_iat_current_pid();
    uint32_t length = railway_audio_iat_module_name(NULL, application_path, PATH_CAPACITY);
    if (!pid || !length || length >= PATH_CAPACITY)
        return;
    while (length && application_path[length - 1] != '\\' && application_path[length - 1] != '/')
        --length;

    static const char16_t filename[] = u"Railway_Sound\\RailwaySound.exe";
    size_t tail = sizeof(filename) / sizeof(filename[0]);
    if (!length || length + tail > PATH_CAPACITY)
        return;
    for (size_t i = 0; i < tail; ++i)
        application_path[length + i] = filename[i];

    static const char16_t program[] = u"RailwaySound.exe ";
    size_t prefix = sizeof(program) / sizeof(program[0]) - 1;
    uint16_t arguments[sizeof(program) / sizeof(program[0]) + 10];
    for (size_t i = 0; i < prefix; ++i)
        arguments[i] = program[i];
    uint16_t reverse[10];
    size_t digits = 0;
    do {
        reverse[digits++] = (uint16_t)('0' + pid % 10);
        pid /= 10;
    } while (pid);
    size_t end = prefix;
    while (digits)
        arguments[end++] = reverse[--digits];
    arguments[end] = 0;

    StartupInfo start = { .size = sizeof(StartupInfo) };
    ProcessInfo process = {0};
    if (railway_audio_iat_create_process(application_path, arguments, NULL, NULL,
                                        0, CREATE_NO_WINDOW, NULL, NULL, &start, &process)) {
        railway_audio_iat_close_handle(process.thread);
        railway_audio_iat_close_handle(process.process);
    }
}
