#include <assert.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <uchar.h>
#include <string.h>
#include "railway_sound_start.c"

volatile uint32_t railway_audio_telemetry_flags;
static unsigned publications;
static unsigned attempted_spawns;
static unsigned closed_threads;
static unsigned closed_processes;
static unsigned process_checks;
static unsigned supplied_flags;
static bool fail_spawn;
static bool fail_path;
static bool alive;
static bool watcher_playing;
static uint64_t now = 100000000;

uint64_t train_clock(void) { return now; }

static bool same(const uint16_t *left, const char16_t *right)
{
    while (*left && *left == *right) {
        ++left;
        ++right;
    }
    return *left == *right;
}

void train_sound_camera(const float camera[16], float height, int mounted)
{
    assert(camera[12] == 8.0f && height == 5.0f && mounted);
    ++publications;
    railway_audio_telemetry_flags = supplied_flags;
}

static uint32_t WIN fake_module(void *module, uint16_t *path, uint32_t capacity)
{
    assert(!module && capacity == PATH_CAPACITY);
    if (fail_path) return 0;
    const char16_t image[] = u"C:\\Steam Library\\Groundwork Simulator\\game.exe";
    size_t length = sizeof(image) / sizeof(image[0]);
    for (size_t index = 0; index < length; ++index) path[index] = image[index];
    return length - 1;
}

static void *WIN fake_mutex(void *security, int owner, const char *name)
{
    assert(!security && !owner && !strcmp(name, "Local\\QuarryNo17RailwaySound-4294967295"));
    return (void *)(uintptr_t)0x9999;
}
static uint32_t WIN fake_last_error(void) { return watcher_playing ? 183 : 0; }
CreateNamedMutex railway_audio_iat_create_mutex = fake_mutex;
CurrentPID railway_audio_iat_last_error = fake_last_error;

static uint32_t WIN fake_pid(void) { return UINT32_MAX; }

static int WIN fake_spawn(const uint16_t *file, uint16_t *args, void *security,
                          void *thread, int inherit, uint32_t options, void *env,
                          const uint16_t *directory, const StartupInfo *start, ProcessInfo *result)
{
    assert(same(file, u"C:\\Steam Library\\Groundwork Simulator\\Railway_Sound\\RailwaySound.exe"));
    assert(same(args, u"RailwaySound.exe 4294967295"));
    assert(options == CREATE_NO_WINDOW && start->size == 104);
    assert(!security && !thread && !inherit && !env && !directory);
    ++attempted_spawns;
    if (fail_spawn) return 0;
    result->process = (void *)(uintptr_t)0x1234;
    result->thread = (void *)(uintptr_t)0x5678;
    alive = true;
    return 1;
}

static int WIN fake_close(void *handle)
{
    if (handle == (void *)(uintptr_t)0x9999) return 1;
    if ((uintptr_t)handle == 0x5678) {
        ++closed_threads;
    } else {
        assert((uintptr_t)handle == 0x1234 && !alive);
        ++closed_processes;
    }
    return 1;
}

static uint32_t WIN fake_wait(void *handle, uint32_t milliseconds)
{
    assert((uintptr_t)handle == 0x1234 && milliseconds == 0);
    ++process_checks;
    return alive ? WAIT_TIMEOUT : 0;
}

ModuleName railway_audio_iat_module_name = fake_module;
CurrentPID railway_audio_iat_current_pid = fake_pid;
Spawn railway_audio_iat_create_process = fake_spawn;
Close railway_audio_iat_close_handle = fake_close;
Wait railway_audio_iat_wait_for_process = fake_wait;

int main(int argc, char **argv)
{
    assert(argc == 2);
    int scenario = atoi(argv[1]);
    watcher_playing = scenario == 3;
    fail_spawn = scenario == 1;
    fail_path = scenario == 2;
    float camera[16] = {[12] = 8};

    supplied_flags = 4;
    for (int i = 0; i < 50; ++i) railway_sound_camera_auto(camera, 5, 1);
    assert(publications == 50 && attempted_spawns == 0 && closed_threads == 0);
    supplied_flags = TRAIN_SOUND_ACTIVE;
    for (int i = 0; i < 50; ++i) railway_sound_camera_auto(camera, 5, 1);
    assert(publications == 100);
    if (watcher_playing) {
        assert(!attempted_spawns);
        watcher_playing = false;
        now += CHECK_INTERVAL;
        railway_sound_camera_auto(camera, 5, 1);
        assert(attempted_spawns == 1);
        return 0;
    }
    assert(attempted_spawns == (fail_path ? 0 : 1));
    assert(closed_threads == (fail_path || fail_spawn ? 0 : 1) && closed_processes == 0);

    // Retries remain bounded, and leaving the railway pauses the check.
    supplied_flags = 0;
    now += CHECK_INTERVAL;
    railway_sound_camera_auto(camera, 5, 1);
    assert(publications == 101 && process_checks == 0);
    fail_path = fail_spawn = false;
    supplied_flags = TRAIN_SOUND_ACTIVE;
    railway_sound_camera_auto(camera, 5, 1);
    assert(publications == 102 && attempted_spawns == (scenario == 1 ? 2 : 1));
    assert(alive && closed_threads == 1 && closed_processes == 0);
    assert(process_checks == (scenario == 0 ? 1 : 0));

    unsigned spawns_before = attempted_spawns;
    now += CHECK_INTERVAL - 1;
    for (int i = 0; i < 50; ++i) railway_sound_camera_auto(camera, 5, 1);
    assert(attempted_spawns == spawns_before);
    alive = false;
    now += 1;
    railway_sound_camera_auto(camera, 5, 1);
    assert(alive && attempted_spawns == spawns_before + 1);
    assert(closed_threads == 2 && closed_processes == 1);
    now += CHECK_INTERVAL;
    railway_sound_camera_auto(camera, 5, 1);
    assert(attempted_spawns == spawns_before + 1);
    return 0;
}
