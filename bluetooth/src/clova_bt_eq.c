/*
 * clova_bt_eq.c — Lightweight LADSPA v1.1 Bass-Boost & Warm Music EQ + Soft-Limiter
 * Tuned specifically for NAVER Clova ON+ single-driver mono smart speaker (Bluetooth A2DP).
 *
 * Chain (mono-summed):
 *   1. Stereo -> Mono sum: 0.5 * (L + R)
 *   2. Subsonic High-Pass (45 Hz, Butterworth Q=0.7071) — protects small cone, frees bass headroom
 *   3. Warm Bass Low-Shelf (125 Hz, slope=0.85, controllable bass_db)
 *   4. Mid-Bass Kick Punch Peaking (80 Hz, Q=1.1, controllable punch_db)
 *   5. Treble Clarity High-Shelf (7500 Hz, slope=0.80, controllable treble_db)
 *   6. Makeup Gain (controllable gain_db) + Smooth Soft-Clipper (linear to 0.75, tanh knee to 0.99)
 */

#include <math.h>
#include <stdlib.h>
#include <string.h>

#ifndef M_PI
#define M_PI 3.14159265358979323846
#endif

/* Standard LADSPA v1.1 ABI definitions (self-contained, zero external headers) */
typedef float LADSPA_Data;
typedef int LADSPA_Properties;
typedef int LADSPA_PortDescriptor;
typedef int LADSPA_PortRangeHintDescriptor;
typedef void *LADSPA_Handle;

#define LADSPA_PROPERTY_HARD_RT_CAPABLE 0x4

#define LADSPA_PORT_INPUT   0x1
#define LADSPA_PORT_OUTPUT  0x2
#define LADSPA_PORT_CONTROL 0x4
#define LADSPA_PORT_AUDIO   0x8

#define LADSPA_HINT_BOUNDED_BELOW 0x1
#define LADSPA_HINT_BOUNDED_ABOVE 0x2
#define LADSPA_HINT_DEFAULT_MIDDLE 0x100

typedef struct {
    LADSPA_PortRangeHintDescriptor HintDescriptor;
    LADSPA_Data LowerBound;
    LADSPA_Data UpperBound;
} LADSPA_PortRangeHint;

typedef struct _LADSPA_Descriptor {
    unsigned long UniqueID;
    const char *Label;
    LADSPA_Properties Properties;
    const char *Name;
    const char *Maker;
    const char *Copyright;
    unsigned long PortCount;
    const LADSPA_PortDescriptor *PortDescriptors;
    const char *const *PortNames;
    const LADSPA_PortRangeHint *PortRangeHints;
    void *ImplementationData;
    LADSPA_Handle (*instantiate)(const struct _LADSPA_Descriptor *Descriptor, unsigned long SampleRate);
    void (*connect_port)(LADSPA_Handle Instance, unsigned long Port, LADSPA_Data *DataLocation);
    void (*activate)(LADSPA_Handle Instance);
    void (*run)(LADSPA_Handle Instance, unsigned long SampleCount);
    void (*run_adding)(LADSPA_Handle Instance, unsigned long SampleCount);
    void (*set_run_adding_gain)(LADSPA_Handle Instance, LADSPA_Data Gain);
    void (*deactivate)(LADSPA_Handle Instance);
    void (*cleanup)(LADSPA_Handle Instance);
} LADSPA_Descriptor;

enum {
    PORT_IN_L = 0,
    PORT_IN_R,
    PORT_OUT_L,
    PORT_OUT_R,
    PORT_BASS_DB,
    PORT_PUNCH_DB,
    PORT_TREBLE_DB,
    PORT_GAIN_DB,
    PORT_COUNT
};

typedef struct {
    float b0, b1, b2, a1, a2;
    float z1, z2;
} Biquad;

static inline float biquad_step(Biquad *q, float x) {
    float y = q->b0 * x + q->z1;
    q->z1 = q->b1 * x - q->a1 * y + q->z2;
    q->z2 = q->b2 * x - q->a2 * y;
    return y;
}

static void biquad_reset(Biquad *q) {
    q->z1 = 0.0f;
    q->z2 = 0.0f;
}

static void biquad_highpass(Biquad *q, float fs, float f0, float Q) {
    float w0 = 2.0f * (float)M_PI * f0 / fs;
    float cw = cosf(w0);
    float sw = sinf(w0);
    float alpha = sw / (2.0f * Q);
    float a0 = 1.0f + alpha;
    q->b0 = ((1.0f + cw) * 0.5f) / a0;
    q->b1 = (-(1.0f + cw)) / a0;
    q->b2 = ((1.0f + cw) * 0.5f) / a0;
    q->a1 = (-2.0f * cw) / a0;
    q->a2 = (1.0f - alpha) / a0;
}

static void biquad_lowshelf(Biquad *q, float fs, float f0, float S, float dB) {
    float A = powf(10.0f, dB / 40.0f);
    float w0 = 2.0f * (float)M_PI * f0 / fs;
    float cw = cosf(w0);
    float sw = sinf(w0);
    float alpha = (sw * 0.5f) * sqrtf((A + 1.0f / A) * (1.0f / S - 1.0f) + 2.0f);
    float two_sqrtA_alpha = 2.0f * sqrtf(A) * alpha;
    float a0 = (A + 1.0f) + (A - 1.0f) * cw + two_sqrtA_alpha;
    q->b0 = (A * ((A + 1.0f) - (A - 1.0f) * cw + two_sqrtA_alpha)) / a0;
    q->b1 = (2.0f * A * ((A - 1.0f) - (A + 1.0f) * cw)) / a0;
    q->b2 = (A * ((A + 1.0f) - (A - 1.0f) * cw - two_sqrtA_alpha)) / a0;
    q->a1 = (-2.0f * ((A - 1.0f) + (A + 1.0f) * cw)) / a0;
    q->a2 = ((A + 1.0f) + (A - 1.0f) * cw - two_sqrtA_alpha) / a0;
}

static void biquad_peaking(Biquad *q, float fs, float f0, float Q, float dB) {
    float A = powf(10.0f, dB / 40.0f);
    float w0 = 2.0f * (float)M_PI * f0 / fs;
    float cw = cosf(w0);
    float sw = sinf(w0);
    float alpha = sw / (2.0f * Q);
    float a0 = 1.0f + alpha / A;
    q->b0 = (1.0f + alpha * A) / a0;
    q->b1 = (-2.0f * cw) / a0;
    q->b2 = (1.0f - alpha * A) / a0;
    q->a1 = (-2.0f * cw) / a0;
    q->a2 = (1.0f - alpha / A) / a0;
}

static void biquad_highshelf(Biquad *q, float fs, float f0, float S, float dB) {
    float A = powf(10.0f, dB / 40.0f);
    float w0 = 2.0f * (float)M_PI * f0 / fs;
    float cw = cosf(w0);
    float sw = sinf(w0);
    float alpha = (sw * 0.5f) * sqrtf((A + 1.0f / A) * (1.0f / S - 1.0f) + 2.0f);
    float two_sqrtA_alpha = 2.0f * sqrtf(A) * alpha;
    float a0 = (A + 1.0f) - (A - 1.0f) * cw + two_sqrtA_alpha;
    q->b0 = (A * ((A + 1.0f) + (A - 1.0f) * cw + two_sqrtA_alpha)) / a0;
    q->b1 = (-2.0f * A * ((A - 1.0f) + (A + 1.0f) * cw)) / a0;
    q->b2 = (A * ((A + 1.0f) + (A - 1.0f) * cw - two_sqrtA_alpha)) / a0;
    q->a1 = (2.0f * ((A - 1.0f) - (A + 1.0f) * cw)) / a0;
    q->a2 = ((A + 1.0f) - (A - 1.0f) * cw - two_sqrtA_alpha) / a0;
}

static inline float soft_limit(float x) {
    const float knee = 0.75f;
    const float head = 0.24f;
    if (x > knee) {
        return knee + head * tanhf((x - knee) / head);
    }
    if (x < -knee) {
        return -knee - head * tanhf((-x - knee) / head);
    }
    return x;
}

typedef struct {
    float fs;
    LADSPA_Data *in_l;
    LADSPA_Data *in_r;
    LADSPA_Data *out_l;
    LADSPA_Data *out_r;
    LADSPA_Data *p_bass;
    LADSPA_Data *p_punch;
    LADSPA_Data *p_treble;
    LADSPA_Data *p_gain;

    float cur_bass, cur_punch, cur_treble, cur_gain, gain_lin;
    Biquad hpf;
    Biquad lowshelf;
    Biquad punch;
    Biquad highshelf;
} ClovaEQ;

static void eq_update_coeffs(ClovaEQ *eq, float bass, float punch, float treble, float gain) {
    eq->cur_bass = bass;
    eq->cur_punch = punch;
    eq->cur_treble = treble;
    eq->cur_gain = gain;
    eq->gain_lin = powf(10.0f, gain / 20.0f);
    biquad_highpass(&eq->hpf, eq->fs, 45.0f, 0.7071f);
    biquad_lowshelf(&eq->lowshelf, eq->fs, 125.0f, 0.85f, bass);
    biquad_peaking(&eq->punch, eq->fs, 80.0f, 1.1f, punch);
    biquad_highshelf(&eq->highshelf, eq->fs, 7500.0f, 0.80f, treble);
}

static LADSPA_Handle eq_instantiate(const LADSPA_Descriptor *d, unsigned long sr) {
    (void)d;
    ClovaEQ *eq = (ClovaEQ *)calloc(1, sizeof(ClovaEQ));
    if (!eq) return NULL;
    eq->fs = (sr > 0) ? (float)sr : 44100.0f;
    eq_update_coeffs(eq, 7.5f, 2.5f, 1.5f, 3.5f);
    return (LADSPA_Handle)eq;
}

static void eq_connect_port(LADSPA_Handle inst, unsigned long port, LADSPA_Data *data) {
    ClovaEQ *eq = (ClovaEQ *)inst;
    switch (port) {
        case PORT_IN_L:      eq->in_l = data; break;
        case PORT_IN_R:      eq->in_r = data; break;
        case PORT_OUT_L:     eq->out_l = data; break;
        case PORT_OUT_R:     eq->out_r = data; break;
        case PORT_BASS_DB:   eq->p_bass = data; break;
        case PORT_PUNCH_DB:  eq->p_punch = data; break;
        case PORT_TREBLE_DB: eq->p_treble = data; break;
        case PORT_GAIN_DB:   eq->p_gain = data; break;
        default: break;
    }
}

static void eq_activate(LADSPA_Handle inst) {
    ClovaEQ *eq = (ClovaEQ *)inst;
    biquad_reset(&eq->hpf);
    biquad_reset(&eq->lowshelf);
    biquad_reset(&eq->punch);
    biquad_reset(&eq->highshelf);
}

static void eq_run(LADSPA_Handle inst, unsigned long count) {
    ClovaEQ *eq = (ClovaEQ *)inst;
    float bass = eq->p_bass ? *eq->p_bass : 7.5f;
    float punch = eq->p_punch ? *eq->p_punch : 2.5f;
    float treble = eq->p_treble ? *eq->p_treble : 1.5f;
    float gain = eq->p_gain ? *eq->p_gain : 3.5f;

    if (bass != eq->cur_bass || punch != eq->cur_punch ||
        treble != eq->cur_treble || gain != eq->cur_gain) {
        eq_update_coeffs(eq, bass, punch, treble, gain);
    }

    const float *in_l = eq->in_l;
    const float *in_r = eq->in_r;
    float *out_l = eq->out_l;
    float *out_r = eq->out_r;
    float glin = eq->gain_lin;

    for (unsigned long i = 0; i < count; i++) {
        float x = 0.5f * (in_l[i] + in_r[i]);
        x = biquad_step(&eq->hpf, x);
        x = biquad_step(&eq->lowshelf, x);
        x = biquad_step(&eq->punch, x);
        x = biquad_step(&eq->highshelf, x);
        x = soft_limit(x * glin);
        out_l[i] = x;
        out_r[i] = x;
    }
}

static void eq_cleanup(LADSPA_Handle inst) {
    free(inst);
}

static const LADSPA_PortDescriptor port_descs[PORT_COUNT] = {
    LADSPA_PORT_INPUT  | LADSPA_PORT_AUDIO,
    LADSPA_PORT_INPUT  | LADSPA_PORT_AUDIO,
    LADSPA_PORT_OUTPUT | LADSPA_PORT_AUDIO,
    LADSPA_PORT_OUTPUT | LADSPA_PORT_AUDIO,
    LADSPA_PORT_INPUT  | LADSPA_PORT_CONTROL,
    LADSPA_PORT_INPUT  | LADSPA_PORT_CONTROL,
    LADSPA_PORT_INPUT  | LADSPA_PORT_CONTROL,
    LADSPA_PORT_INPUT  | LADSPA_PORT_CONTROL,
};

static const char *const port_names[PORT_COUNT] = {
    "Input L",
    "Input R",
    "Output L",
    "Output R",
    "Bass Shelf dB",
    "Bass Punch dB",
    "Treble Shelf dB",
    "Makeup Gain dB",
};

static const LADSPA_PortRangeHint port_hints[PORT_COUNT] = {
    { 0, 0.0f, 0.0f },
    { 0, 0.0f, 0.0f },
    { 0, 0.0f, 0.0f },
    { 0, 0.0f, 0.0f },
    { LADSPA_HINT_BOUNDED_BELOW | LADSPA_HINT_BOUNDED_ABOVE, -12.0f, 15.0f },
    { LADSPA_HINT_BOUNDED_BELOW | LADSPA_HINT_BOUNDED_ABOVE, -12.0f, 12.0f },
    { LADSPA_HINT_BOUNDED_BELOW | LADSPA_HINT_BOUNDED_ABOVE, -12.0f, 12.0f },
    { LADSPA_HINT_BOUNDED_BELOW | LADSPA_HINT_BOUNDED_ABOVE, -12.0f, 12.0f },
};

static const LADSPA_Descriptor eq_desc = {
    .UniqueID = 0x434C5601UL,
    .Label = "clova_bt_eq",
    .Properties = LADSPA_PROPERTY_HARD_RT_CAPABLE,
    .Name = "Clova ON+ Bluetooth Warm Bass EQ",
    .Maker = "Clova-Xiaozhi",
    .Copyright = "MIT",
    .PortCount = PORT_COUNT,
    .PortDescriptors = port_descs,
    .PortNames = port_names,
    .PortRangeHints = port_hints,
    .ImplementationData = NULL,
    .instantiate = eq_instantiate,
    .connect_port = eq_connect_port,
    .activate = eq_activate,
    .run = eq_run,
    .run_adding = NULL,
    .set_run_adding_gain = NULL,
    .deactivate = NULL,
    .cleanup = eq_cleanup,
};

const LADSPA_Descriptor *ladspa_descriptor(unsigned long index) {
    return (index == 0) ? &eq_desc : NULL;
}
