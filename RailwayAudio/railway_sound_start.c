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
typedef void *(WIN *CreateNamedMutex)(void *, int, const char *);
typedef uint32_t (WIN *Wait)(void *, uint32_t);
typedef int (WIN *Spawn)(const uint16_t *, uint16_t *, void *, void *, int, uint32_t,
                         void *, const uint16_t *, const StartupInfo *, ProcessInfo *);

extern ModuleName railway_audio_iat_module_name HIDDEN;
extern CurrentPID railway_audio_iat_current_pid HIDDEN;
extern CreateNamedMutex railway_audio_iat_create_mutex HIDDEN;
extern CurrentPID railway_audio_iat_last_error HIDDEN;
extern Spawn railway_audio_iat_create_process HIDDEN;
extern Close railway_audio_iat_close_handle HIDDEN;
extern Wait railway_audio_iat_wait_for_process HIDDEN;
extern volatile uint32_t railway_audio_telemetry_flags HIDDEN;
extern void train_sound_camera(const float camera[16], float height, int mounted) HIDDEN;
extern uint64_t train_clock(void) HIDDEN;

enum {
    PATH_CAPACITY = 32768, TRAIN_SOUND_ACTIVE = 1, CREATE_NO_WINDOW = 0x08000000,
    WAIT_TIMEOUT = 0x102, CHECK_INTERVAL = 20000000 /* 2 s, train clock uses 100 ns units. */
};
static uint8_t checking;
static uint8_t checked;
static uint64_t last_check;
static void *helper_process;
static uint16_t application_path[PATH_CAPACITY];

/* The camera publisher uses the System V ABI. */
void HIDDEN railway_sound_camera_auto(const float camera[16], float height, int mounted)
{
    train_sound_camera(camera, height, mounted);
    if (!(__atomic_load_n(&railway_audio_telemetry_flags, __ATOMIC_ACQUIRE) & TRAIN_SOUND_ACTIVE) ||
        __atomic_test_and_set(&checking, __ATOMIC_ACQUIRE))
        return;

    uint64_t now = train_clock();
    if (checked && now >= last_check && now - last_check < CHECK_INTERVAL)
        goto done;
    last_check = now;
    checked = 1;
    if (helper_process) {
        if (railway_audio_iat_wait_for_process(helper_process, 0) == WAIT_TIMEOUT)
            goto done;
        railway_audio_iat_close_handle(helper_process);
        helper_process = NULL;
    }

    uint32_t pid = railway_audio_iat_current_pid();
    uint32_t length = railway_audio_iat_module_name(NULL, application_path, PATH_CAPACITY);
    if (!pid || !length || length >= PATH_CAPACITY)
        goto done;
    while (length && application_path[length - 1] != '\\' && application_path[length - 1] != '/')
        --length;

    static const char16_t filename[] = u"Railway_Sound\\RailwaySound.exe";
    size_t tail = sizeof(filename) / sizeof(filename[0]);
    if (!length || length + tail > PATH_CAPACITY)
        goto done;
    for (size_t i = 0; i < tail; ++i)
        application_path[length + i] = filename[i];

    static const char16_t program[] = u"RailwaySound.exe ";
    size_t prefix = sizeof(program) / sizeof(program[0]) - 1;
    uint16_t arguments[sizeof(program) / sizeof(program[0]) + 10];
    for (size_t i = 0; i < prefix; ++i)
        arguments[i] = program[i];
    static const char owner_prefix[] = "Local\\QuarryNo17RailwaySound-";
    char owner[sizeof(owner_prefix) + 10];
    size_t owner_end = sizeof(owner_prefix) - 1;
    for (size_t i = 0; i < owner_end; ++i) owner[i] = owner_prefix[i];
    uint16_t reverse[10];
    size_t digits = 0;
    do {
        reverse[digits++] = (uint16_t)('0' + pid % 10);
        pid /= 10;
    } while (pid);
    size_t end = prefix;
    while (digits) {
        uint16_t digit = reverse[--digits];
        arguments[end++] = digit;
        owner[owner_end++] = (char)digit;
    }
    owner[owner_end] = 0;
    void *marker = railway_audio_iat_create_mutex(NULL, 0, owner);
    if (marker) {
        int already_playing = railway_audio_iat_last_error() == 183; /* ERROR_ALREADY_EXISTS */
        railway_audio_iat_close_handle(marker);
        if (already_playing) goto done;
    }
    arguments[end] = 0;

    StartupInfo start = { .size = sizeof(StartupInfo) };
    ProcessInfo process = {0};
    if (railway_audio_iat_create_process(application_path, arguments, NULL, NULL,
                                        0, CREATE_NO_WINDOW, NULL, NULL, &start, &process)) {
        railway_audio_iat_close_handle(process.thread);
        helper_process = process.process;
    }

done:
    __atomic_clear(&checking, __ATOMIC_RELEASE);
}
