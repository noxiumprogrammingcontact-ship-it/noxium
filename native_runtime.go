package main

// nativeRuntimeC is embedded into generated programs so every native build
// has one consistent value model before higher-level lowering is added.
const nativeRuntimeC = `
typedef enum {
    NOX_NIL = 0,
    NOX_BOOL,
    NOX_INT,
    NOX_FLOAT,
    NOX_TEXT,
    NOX_LIST,
    NOX_MAP,
    NOX_STRUCT
} NoxTag;

typedef struct NoxValue NoxValue;

typedef struct {
    size_t count;
    size_t capacity;
    NoxValue *items;
} NoxList;

typedef struct {
    size_t count;
    size_t capacity;
    char **keys;
    NoxValue *values;
} NoxMap;

struct NoxValue {
    NoxTag tag;
    size_t refs;
    union {
        int boolean;
        long long integer;
        double number;
        char *text;
        NoxList *list;
        NoxMap *map;
    } as;
};

static NoxValue nox_nil(void) {
    NoxValue value = { NOX_NIL, 1, { 0 } };
    return value;
}

static NoxValue nox_bool(int boolean) {
    NoxValue value = { NOX_BOOL, 1, { 0 } };
    value.as.boolean = boolean != 0;
    return value;
}

static NoxValue nox_int(long long integer) {
    NoxValue value = { NOX_INT, 1, { 0 } };
    value.as.integer = integer;
    return value;
}

static NoxValue nox_float(double number) {
    NoxValue value = { NOX_FLOAT, 1, { 0 } };
    value.as.number = number;
    return value;
}

static char *nox_copy_text(const char *text) {
    const char *source = text ? text : "";
    size_t length = strlen(source);
    char *copy = (char *)malloc(length + 1);
    if (!copy) return NULL;
    memcpy(copy, source, length + 1);
    return copy;
}

static NoxValue nox_text(const char *text) {
    NoxValue value = { NOX_TEXT, 1, { 0 } };
    value.as.text = nox_copy_text(text);
    return value;
}

static NoxValue nox_list(void) {
    NoxValue value = { NOX_LIST, 1, { 0 } };
    value.as.list = (NoxList *)calloc(1, sizeof(NoxList));
    return value;
}

static NoxValue nox_map(void) {
    NoxValue value = { NOX_MAP, 1, { 0 } };
    value.as.map = (NoxMap *)calloc(1, sizeof(NoxMap));
    return value;
}

static int nox_list_push(NoxValue list, NoxValue item);
static int nox_map_set(NoxValue map, const char *key, NoxValue value);

static NoxValue nox_list_from(size_t count, ...) {
    NoxValue list = nox_list();
    va_list args;
    va_start(args, count);
    for (size_t i = 0; i < count; i++)
        nox_list_push(list, va_arg(args, NoxValue));
    va_end(args);
    return list;
}

static NoxValue nox_map_from(size_t count, ...) {
    NoxValue map = nox_map();
    va_list args;
    va_start(args, count);
    for (size_t i = 0; i < count; i++) {
        const char *key = va_arg(args, const char *);
        NoxValue value = va_arg(args, NoxValue);
        nox_map_set(map, key, value);
    }
    va_end(args);
    return map;
}

static NoxValue nox_struct(void) {
    NoxValue value = nox_map();
    value.tag = NOX_STRUCT;
    return value;
}

static void nox_release(NoxValue value);

static void nox_release_map(NoxMap *map) {
    if (!map) return;
    for (size_t i = 0; i < map->count; i++) {
        free(map->keys[i]);
        nox_release(map->values[i]);
    }
    free(map->keys);
    free(map->values);
    free(map);
}

static void nox_release(NoxValue value) {
    if (value.refs > 1) return;
    if (value.tag == NOX_TEXT) free(value.as.text);
    if (value.tag == NOX_LIST && value.as.list) {
        for (size_t i = 0; i < value.as.list->count; i++)
            nox_release(value.as.list->items[i]);
        free(value.as.list->items);
        free(value.as.list);
    }
    if ((value.tag == NOX_MAP || value.tag == NOX_STRUCT) && value.as.map)
        nox_release_map(value.as.map);
}

static int nox_truthy(NoxValue value) {
    switch (value.tag) {
    case NOX_BOOL: return value.as.boolean;
    case NOX_INT: return value.as.integer != 0;
    case NOX_FLOAT: return value.as.number != 0.0;
    case NOX_TEXT: return value.as.text && value.as.text[0] != '\0';
    case NOX_LIST: return value.as.list && value.as.list->count != 0;
    case NOX_MAP:
    case NOX_STRUCT: return value.as.map && value.as.map->count != 0;
    default: return 0;
    }
}

static double nox_number(NoxValue value) {
    if (value.tag == NOX_FLOAT) return value.as.number;
    if (value.tag == NOX_INT) return (double)value.as.integer;
    if (value.tag == NOX_BOOL) return (double)value.as.boolean;
    if (value.tag == NOX_TEXT) return strtod(value.as.text ? value.as.text : "0", NULL);
    return 0.0;
}

static const char *nox_type_name(NoxValue value) {
    switch (value.tag) {
    case NOX_NIL: return "nil";
    case NOX_BOOL: return "bool";
    case NOX_INT: return "int";
    case NOX_FLOAT: return "float";
    case NOX_TEXT: return "string";
    case NOX_LIST: return "list";
    case NOX_MAP: return "map";
    case NOX_STRUCT: return "struct";
    default: return "value";
    }
}

typedef struct {
    int active;
    const char *kind;
    char *message;
} NoxErrorState;

static NoxErrorState nox_error_state = { 0, NULL, NULL };

static void nox_error_clear(void) {
    free(nox_error_state.message);
    nox_error_state.active = 0;
    nox_error_state.kind = NULL;
    nox_error_state.message = NULL;
}

static void nox_error_set(const char *kind, const char *message) {
    nox_error_clear();
    nox_error_state.active = 1;
    nox_error_state.kind = kind ? kind : "runtime";
    nox_error_state.message = nox_copy_text(message);
}

static long long nox_change_int(const char *text) {
    char *end = NULL;
    long long value = strtoll(text ? text : "", &end, 10);
    if (!text || end == text || (end && *end != '\0')) {
        nox_error_set("conversion", "cannot change value to int");
        return 0;
    }
    return value;
}

static double nox_change_float(const char *text) {
    char *end = NULL;
    double value = strtod(text ? text : "", &end);
    if (!text || end == text || (end && *end != '\0')) {
        nox_error_set("conversion", "cannot change value to float");
        return 0.0;
    }
    return value;
}

static double nox_math_root(double value) { return sqrt(value); }
static double nox_math_power(double base, double exponent) { return pow(base, exponent); }
static double nox_math_abs(double value) { return fabs(value); }
static double nox_math_floor(double value) { return floor(value); }
static double nox_math_ceil(double value) { return ceil(value); }
static double nox_math_round(double value) { return round(value); }
static double nox_math_rem(double left, double right) { return fmod(left, right); }
static double nox_math_sin(double value) { return sin(value); }
static double nox_math_cos(double value) { return cos(value); }
static double nox_math_tan(double value) { return tan(value); }
static double nox_math_log(double value) { return log(value); }
static double nox_math_log10(double value) { return log10(value); }
static double nox_math_min(double left, double right) { return left < right ? left : right; }
static double nox_math_max(double left, double right) { return left > right ? left : right; }
static int nox_is_letter(const char *text) {
    return text && ((text[0] >= 'a' && text[0] <= 'z') ||
        (text[0] >= 'A' && text[0] <= 'Z')) && text[1] == '\0';
}
static int nox_is_digit(const char *text) {
    return text && text[0] >= '0' && text[0] <= '9' && text[1] == '\0';
}
static int nox_is_space(const char *text) {
    return text && (text[0] == ' ' || text[0] == '\t' || text[0] == '\n') &&
        text[1] == '\0';
}
static long long nox_workers(void) {
#ifdef _SC_NPROCESSORS_ONLN
    long count = sysconf(_SC_NPROCESSORS_ONLN);
    return count > 0 ? count : 1;
#else
    return 1;
#endif
}
static double nox_distance(double x1, double y1, double x2, double y2) {
    return hypot(x2 - x1, y2 - y1);
}
static double nox_clamp(double value, double low, double high) {
    return value < low ? low : (value > high ? high : value);
}

static int nox_change_bool(const char *text) {
    if (text && (strcmp(text, "true") == 0 || strcmp(text, "1") == 0))
        return 1;
    if (text && (strcmp(text, "false") == 0 || strcmp(text, "0") == 0))
        return 0;
    nox_error_set("conversion", "cannot change value to bool");
    return 0;
}

static int nox_list_push(NoxValue list, NoxValue item) {
    if (list.tag != NOX_LIST || !list.as.list) return 0;
    NoxList *target = list.as.list;
    if (target->count == target->capacity) {
        size_t next = target->capacity ? target->capacity * 2 : 8;
        NoxValue *items = (NoxValue *)realloc(target->items, next * sizeof(NoxValue));
        if (!items) return 0;
        target->items = items;
        target->capacity = next;
    }
    target->items[target->count++] = item;
    return 1;
}

static NoxValue nox_list_get(NoxValue list, size_t index) {
    if (list.tag != NOX_LIST || !list.as.list || index >= list.as.list->count)
        return nox_nil();
    return list.as.list->items[index];
}

static int nox_map_set(NoxValue map, const char *key, NoxValue value) {
    if (!map.as.map || (map.tag != NOX_MAP && map.tag != NOX_STRUCT)) return 0;
    NoxMap *target = map.as.map;
    for (size_t i = 0; i < target->count; i++) {
        if (strcmp(target->keys[i], key) == 0) {
            nox_release(target->values[i]);
            target->values[i] = value;
            return 1;
        }
    }
    if (target->count == target->capacity) {
        size_t next = target->capacity ? target->capacity * 2 : 8;
        char **keys = (char **)realloc(target->keys, next * sizeof(char *));
        NoxValue *values = (NoxValue *)realloc(target->values, next * sizeof(NoxValue));
        if (!keys || !values) {
            free(keys);
            free(values);
            return 0;
        }
        target->keys = keys;
        target->values = values;
        target->capacity = next;
    }
    target->keys[target->count] = nox_copy_text(key);
    target->values[target->count++] = value;
    return target->keys[target->count - 1] != NULL;
}

static NoxValue nox_map_get(NoxValue map, const char *key) {
    if (!map.as.map || (map.tag != NOX_MAP && map.tag != NOX_STRUCT))
        return nox_nil();
    for (size_t i = 0; i < map.as.map->count; i++)
        if (strcmp(map.as.map->keys[i], key) == 0)
            return map.as.map->values[i];
    return nox_nil();
}

static char *nox_to_text(NoxValue value) {
    char buffer[64];
    switch (value.tag) {
    case NOX_NIL: return nox_copy_text("nil");
    case NOX_TEXT: return nox_copy_text(value.as.text);
    case NOX_BOOL: return nox_copy_text(value.as.boolean ? "true" : "false");
    case NOX_INT:
        snprintf(buffer, sizeof(buffer), "%lld", value.as.integer);
        return nox_copy_text(buffer);
    case NOX_FLOAT:
        snprintf(buffer, sizeof(buffer), "%g", value.as.number);
        return nox_copy_text(buffer);
    default: return nox_copy_text("<value>");
    }
}

static void nox_print_value(NoxValue value) {
    char *text = nox_to_text(value);
    printf("%s\n", text ? text : "");
    free(text);
}

static long long nox_length(NoxValue value) {
    if (value.tag == NOX_LIST && value.as.list) return (long long)value.as.list->count;
    if ((value.tag == NOX_MAP || value.tag == NOX_STRUCT) && value.as.map)
        return (long long)value.as.map->count;
    if (value.tag == NOX_TEXT && value.as.text) return (long long)strlen(value.as.text);
    return 0;
}

static long long nox_text_length(const char *text) {
    return text ? (long long)strlen(text) : 0;
}

static char *nox_text_upper(const char *text) {
    char *result = nox_copy_text(text);
    if (!result) return NULL;
    for (char *p = result; *p; p++)
        if (*p >= 'a' && *p <= 'z') *p = (char)(*p - 'a' + 'A');
    return result;
}

static char *nox_text_lower(const char *text) {
    char *result = nox_copy_text(text);
    if (!result) return NULL;
    for (char *p = result; *p; p++)
        if (*p >= 'A' && *p <= 'Z') *p = (char)(*p - 'A' + 'a');
    return result;
}

static char *nox_text_trim(const char *text) {
    if (!text) return nox_copy_text("");
    while (*text == ' ' || *text == '\t' || *text == '\n') text++;
    const char *end = text + strlen(text);
    while (end > text && (end[-1] == ' ' || end[-1] == '\t' || end[-1] == '\n')) end--;
    size_t length = (size_t)(end - text);
    char *result = (char *)malloc(length + 1);
    if (!result) return NULL;
    memcpy(result, text, length);
    result[length] = '\0';
    return result;
}

static int nox_text_contains(const char *text, const char *needle) {
    return text && needle && strstr(text, needle) != NULL;
}

static int nox_text_starts(const char *text, const char *prefix) {
    if (!text || !prefix) return 0;
    return strncmp(text, prefix, strlen(prefix)) == 0;
}

static int nox_text_ends(const char *text, const char *suffix) {
    if (!text || !suffix) return 0;
    size_t text_len = strlen(text), suffix_len = strlen(suffix);
    return suffix_len <= text_len &&
        strcmp(text + text_len - suffix_len, suffix) == 0;
}
`
