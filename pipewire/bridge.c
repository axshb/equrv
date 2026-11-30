#include "bridge.h"
#include <pipewire/impl.h>
#include <pipewire/extensions/metadata.h>
#include <spa/param/props.h>
#include <spa/pod/builder.h>
#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define MAX_SINKS 128

struct sink {
    uint32_t id;
    int priority;
    char *name;
    char *description;
};

struct eq_backend {
    struct pw_main_loop *loop;
    struct pw_context *context;
    struct pw_core *core;
    struct pw_registry *registry;
    struct pw_metadata *metadata;
    struct pw_impl_module *module; // the loaded filter-chain
    struct pw_node *node;          // the EQurv sink inside it
    uint32_t node_id;
    struct spa_hook core_hook, registry_hook, metadata_hook, module_hook;
    struct sink sinks[MAX_SINKS];
    int n_sinks;
    char *default_sink;
    int error;
    char message[512];
};

static void set_error(struct eq_backend *b, int res, const char *message) {
    b->error = res;
    snprintf(b->message, sizeof(b->message), "%s", message);
}

static void on_core_error(void *data, uint32_t id, int seq, int res, const char *message) {
    if (res < 0)
        set_error(data, res, message ? message : strerror(-res));
}

static const struct pw_core_events core_events = {
    PW_VERSION_CORE_EVENTS,
    .error = on_core_error,
};

static int on_metadata(void *data, uint32_t subject, const char *key, const char *type, const char *value) {
    struct eq_backend *b = data;
    if (subject != PW_ID_CORE || !key || strcmp(key, "default.audio.sink") != 0)
        return 0;
    free(b->default_sink);
    b->default_sink = value ? strdup(value) : NULL;
    return 0;
}

static const struct pw_metadata_events metadata_events = {
    PW_VERSION_METADATA_EVENTS,
    .property = on_metadata,
};

static int is_true(const char *value) {
    return value && (strcmp(value, "true") == 0 || strcmp(value, "1") == 0);
}

static void add_metadata(struct eq_backend *b, uint32_t id, const char *type, const struct spa_dict *props) {
    const char *name = spa_dict_lookup(props, PW_KEY_METADATA_NAME);
    if (b->metadata || !name || strcmp(name, "default") != 0)
        return;
    b->metadata = pw_registry_bind(b->registry, id, type, PW_VERSION_METADATA, 0);
    if (b->metadata)
        pw_metadata_add_listener(b->metadata, &b->metadata_hook, &metadata_events, b);
}

static void add_node(struct eq_backend *b, uint32_t id, const char *type, const struct spa_dict *props) {
    const char *name = spa_dict_lookup(props, PW_KEY_NODE_NAME);
    const char *media_class = spa_dict_lookup(props, PW_KEY_MEDIA_CLASS);
    const char *description = spa_dict_lookup(props, PW_KEY_NODE_DESCRIPTION);
    const char *priority = spa_dict_lookup(props, PW_KEY_PRIORITY_SESSION);
    if (!name)
        return;

    if (strcmp(name, "equrv.input") == 0 && b->module && !b->node) {
        b->node = pw_registry_bind(b->registry, id, type, PW_VERSION_NODE, 0);
        b->node_id = id;
    }

    // only hardware outputs are listed, so EQurv never routes into itself or another virtual sink
    if (!media_class || strcmp(media_class, "Audio/Sink") != 0)
        return;
    if (strncmp(name, "equrv.", 6) == 0 || is_true(spa_dict_lookup(props, PW_KEY_NODE_VIRTUAL)))
        return;
    if (b->n_sinks >= MAX_SINKS)
        return;

    struct sink *sink = &b->sinks[b->n_sinks++];
    sink->id = id;
    sink->priority = priority ? atoi(priority) : 0;
    sink->name = strdup(name);
    sink->description = strdup(description ? description : name);
}

static void on_global(void *data, uint32_t id, uint32_t permissions, const char *type,
                      uint32_t version, const struct spa_dict *props) {
    if (!props)
        return;
    if (strcmp(type, PW_TYPE_INTERFACE_Metadata) == 0)
        add_metadata(data, id, type, props);
    else if (strcmp(type, PW_TYPE_INTERFACE_Node) == 0)
        add_node(data, id, type, props);
}

static void on_global_remove(void *data, uint32_t id) {
    struct eq_backend *b = data;
    if (b->node && id == b->node_id) {
        pw_proxy_destroy((struct pw_proxy *)b->node);
        b->node = NULL;
        set_error(b, -ENODEV, "EQ sink disappeared");
    }
    for (int i = 0; i < b->n_sinks; i++) {
        if (b->sinks[i].id != id)
            continue;
        free(b->sinks[i].name);
        free(b->sinks[i].description);
        b->n_sinks--;
        b->sinks[i] = b->sinks[b->n_sinks];
        break;
    }
}

static const struct pw_registry_events registry_events = {
    PW_VERSION_REGISTRY_EVENTS,
    .global = on_global,
    .global_remove = on_global_remove,
};

static void on_module_destroy(void *data) {
    struct eq_backend *b = data;
    spa_hook_remove(&b->module_hook);
    b->module = NULL;
    set_error(b, -EPIPE, "PipeWire filter module stopped");
}

static const struct pw_impl_module_events module_events = {
    PW_VERSION_IMPL_MODULE_EVENTS,
    .destroy = on_module_destroy,
};

struct eq_backend *eq_open(void) {
    pw_init(NULL, NULL);
    struct eq_backend *b = calloc(1, sizeof(*b));
    if (!b) {
        pw_deinit();
        return NULL;
    }
    b->loop = pw_main_loop_new(NULL);
    if (b->loop)
        b->context = pw_context_new(pw_main_loop_get_loop(b->loop), NULL, 0);
    if (b->context)
        b->core = pw_context_connect(b->context, NULL, 0);
    if (b->core)
        b->registry = pw_core_get_registry(b->core, PW_VERSION_REGISTRY, 0);
    if (!b->registry) {
        eq_close(b);
        return NULL;
    }
    pw_core_add_listener(b->core, &b->core_hook, &core_events, b);
    pw_registry_add_listener(b->registry, &b->registry_hook, &registry_events, b);
    return b;
}

void eq_close(struct eq_backend *b) {
    if (!b)
        return;
    if (b->module)
        pw_impl_module_destroy(b->module);
    if (b->node)
        pw_proxy_destroy((struct pw_proxy *)b->node);
    if (b->metadata)
        pw_proxy_destroy((struct pw_proxy *)b->metadata);
    if (b->registry)
        pw_proxy_destroy((struct pw_proxy *)b->registry);
    if (b->core)
        pw_core_disconnect(b->core);
    if (b->context)
        pw_context_destroy(b->context);
    if (b->loop)
        pw_main_loop_destroy(b->loop);
    for (int i = 0; i < b->n_sinks; i++) {
        free(b->sinks[i].name);
        free(b->sinks[i].description);
    }
    free(b->default_sink);
    free(b);
    pw_deinit();
}

int eq_iterate(struct eq_backend *b, int timeout_ms) {
    int res = pw_loop_iterate(pw_main_loop_get_loop(b->loop), timeout_ms);
    if (res == -EINTR) // Go's runtime signals can interrupt the poll
        res = 0;
    if (res < 0 && !b->error)
        set_error(b, res, strerror(-res));
    return b->error ? b->error : res;
}

int eq_load(struct eq_backend *b, const char *args) {
    b->module = pw_context_load_module(b->context, "libpipewire-module-filter-chain", args, NULL);
    if (!b->module) {
        int res = -errno;
        snprintf(b->message, sizeof(b->message), "%s", strerror(errno));
        return res;
    }
    pw_impl_module_add_listener(b->module, &b->module_hook, &module_events, b);
    return 0;
}

int eq_ready(struct eq_backend *b) {
    return b->node != NULL && !b->error;
}

int eq_apply(struct eq_backend *b, const float *gains, float preamp) {
    if (!b->node)
        return -ENODEV;
    uint8_t buffer[4096];
    struct spa_pod_builder builder = SPA_POD_BUILDER_INIT(buffer, sizeof(buffer));
    struct spa_pod_frame object, params;

    // Props { params: [ "preamp:Mult", x, "band0:Gain", y, ... ] }
    spa_pod_builder_push_object(&builder, &object, SPA_TYPE_OBJECT_Props, SPA_PARAM_Props);
    spa_pod_builder_prop(&builder, SPA_PROP_params, 0);
    spa_pod_builder_push_struct(&builder, &params);
    spa_pod_builder_string(&builder, "preamp:Mult");
    spa_pod_builder_float(&builder, preamp);
    for (int i = 0; i < 10; i++) {
        char key[32];
        snprintf(key, sizeof(key), "band%d:Gain", i);
        spa_pod_builder_string(&builder, key);
        spa_pod_builder_float(&builder, gains[i]);
    }
    spa_pod_builder_pop(&builder, &params);
    struct spa_pod *pod = spa_pod_builder_pop(&builder, &object);
    return pw_node_set_param(b->node, SPA_PARAM_Props, 0, pod);
}

const char *eq_error(struct eq_backend *b) { return b->message; }
int eq_sink_count(struct eq_backend *b) { return b->n_sinks; }
const char *eq_sink_name(struct eq_backend *b, int i) { return b->sinks[i].name; }
const char *eq_sink_description(struct eq_backend *b, int i) { return b->sinks[i].description; }
uint32_t eq_sink_id(struct eq_backend *b, int i) { return b->sinks[i].id; }
int eq_sink_priority(struct eq_backend *b, int i) { return b->sinks[i].priority; }
const char *eq_default_sink(struct eq_backend *b) { return b->default_sink; }
