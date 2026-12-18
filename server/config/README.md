# Server configuration

Aqua reads YAML from the directory passed with `-config-dir` (default `./config`).
Only this README is kept in `config/`; example configuration files live in
`deploy/config/`.

From the repository root (or from `server/` with `../deploy/config/...`):

```bash
cp deploy/config/app.example.yaml server/config/app.yaml
cp deploy/config/admin.example.yaml server/config/admin.yaml
```

Then replace all placeholders. For local development, generate an RSA key pair for JWT:

```bash
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out jwt_private.pem
openssl rsa -pubout -in jwt_private.pem -out jwt_public.pem
```

Point `jwt.private_key_path` and `jwt.public_key_path` at those files, or mount
them at `/run/secrets/` in production. Never commit the generated keys.
