# Noxium v1 Stdlib (Step 5)

Stable module names (use `import c all` or import individually):

- `io`: `print`, `read_line`, `read_text_file`, `write_text_file`, `append_text_file`, `file_exists`, `format_text`
- `text`: `length/join/split/trim/find/replace/upper/lower/has` (+ long names)
- `math`: `sqrt/power/abs/floor/ceil/round/min/max` (+ long names)
- `data`: list/map helpers (`length_of`, `append_to_list`, `keys_of`, `values_of`, `has_key`, `contains_item`, `range_from_to`, ...)
- `noxmap`: `make/get/set/put/has/delete/remove/keys/values/len/merge`
- `fs`: `read/write/append/exists/is_file/size/modified/abs/name` (file system)
- `json`: `encode/decode/pretty/read/make/parse`
- `time`: `now/stamp/sleep`
- `net`: `http_*` helpers
- `types`: `change_to/can_change_to/type_of`
- `convert/memory/characters`: conversion and char helpers

Policy:
- Canonical names documented here are stable in v1.
- Old aliases may remain for compatibility but are not preferred in docs.
- New names follow English, lowercase, verb/noun style.
