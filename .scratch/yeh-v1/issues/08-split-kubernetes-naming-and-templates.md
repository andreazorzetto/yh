# 08: Split file names from Kubernetes metadata and `--name` templates

**What to build:** Split files for Kubernetes documents are named `NNN-<kind>-<namespace>-<name>.yaml`, so documents are recognizable at a glance. Users can choose their own naming with `--name`, a template for the part after the index.

**Blocked by:** 07 (`yeh split` core)

**Status:** ready-for-agent

- [ ] Documents with `kind` and `metadata.name` are named `NNN-<kind>-<name>.yaml`, with `-<namespace>` inserted before the name when `metadata.namespace` is present
- [ ] Name parts are lowercased and made filesystem-safe
- [ ] Documents without `kind` or `metadata.name`, or that cannot be read for naming (invalid YAML), fall back to `NNN.yaml` and are still written
- [ ] `--name TPL` renders a Go template with `.Kind`, `.Name`, `.Namespace` and `.APIVersion` (empty when absent); the index prefix is always prepended outside the template
- [ ] `.yaml` is appended unless the rendered name already ends in `.yaml` or `.yml`
- [ ] An invalid template fails before anything is written
- [ ] Reading metadata never changes split file content
- [ ] Tests cover kind/name/namespace combinations, unsafe characters, invalid YAML fallback, templates with each field and extension handling
