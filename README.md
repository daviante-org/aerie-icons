<p align="center">
  <img src="./icon.svg" alt="Aerie Icons" width="84" height="84" />
</p>

<h1 align="center">Aerie Icons</h1>

<p align="center">
  Self-controlled, zero-CVE icon pack mirror for <a href="https://github.com/daviante-org/Aerie">Aerie</a>, synced weekly from <a href="https://github.com/homarr-labs/dashboard-icons"><code>homarr-labs/dashboard-icons</code></a> (<code>svg/</code> only).
</p>

Published in two formats from the exact same weekly snapshot:
1. **GitHub Pages Mirror**: `https://daviante-org.github.io/aerie-icons/svg/<name>.svg`
2. **Air-Gapped OCI Data Image (`FROM scratch`, 0 OS CVEs)**: `ghcr.io/daviante-org/aerie-icons:<YYYY.MM.DD>`

---

## Option 1 — GitHub Pages Mirror (Simplest)

Point Aerie's server-side RAM icon cache to this mirror in `aerie.yaml` (browsers still make **zero** external requests):

```yaml
ui:
  icons:
    pack: dashboard-icons
    base_url: https://daviante-org.github.io/aerie-icons/svg
```

---

## Option 2 — 100% Air-Gapped / Offline Kubernetes (`initContainer`)

Run the `FROM scratch` data image as a ~1s `initContainer` to copy SVGs into an `emptyDir` mounted at `/etc/aerie/assets/icons`, and set `ui.icons.pack: off`:

```yaml
initContainers:
  - name: copy-icons
    image: ghcr.io/daviante-org/aerie-icons:2026.12.23
    args: ["/dest"]
    securityContext:
      runAsNonRoot: true
      runAsUser: 65532
      runAsGroup: 65532
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      capabilities:
        drop: ["ALL"]
    volumeMounts:
      - name: aerie-icons
        mountPath: /dest
```

Mount `aerie-icons` at `/etc/aerie/assets/icons` in the `aerie` container with `AERIE_ASSETS_DIR=/etc/aerie/assets`.

---

## Attribution

Icons are mirrored from [homarr-labs/dashboard-icons](https://github.com/homarr-labs/dashboard-icons) (Apache-2.0). All product names, logos, and brands remain the property of their respective owners.
