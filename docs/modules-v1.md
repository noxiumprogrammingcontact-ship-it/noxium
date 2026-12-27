# Noxium v1 Modules

## Import forms
- `import c io` / `import c all` (built-in standard modules)
- `import "path/to/file.nox"` (file module)
- `use ...` and `bring ...` are synonyms.

## Resolution
- Built-in `c ...` modules are resolved by the runtime registry.
- File imports resolve relative to the importing file, then configured std paths.
- A module is loaded once per evaluation context (`Loaded` cache).

## Cycles
- Circular imports are prevented by load-once caching. A module already being/been loaded is not re-executed.

## Exports
- Top-level functions and structs from imported files are registered in the runtime.
- Built-in modules expose namespaced globals (e.g. `io.print`, `noxmap.get`) and/or globals depending on module.

## Stdlib vs user modules
- `c ...` names are reserved for standard/runtime modules.
- File path imports load user/project modules.
