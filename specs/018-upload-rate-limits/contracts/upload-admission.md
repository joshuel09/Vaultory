# Upload contract implementation147

Apply the exact429/503 envelopes and Retry-After ceiling in ../policy.md to live backend/api/openapi.yaml0.7.0. Regenerate frontend/lib/types/api.ts; no handwritten frontend response types. Source403/session401 precede admission; quota429 and unavailable503 precede multipart parsing. After a committed admission existing400/413/415/500 errors still apply and the slot remains spent. “No image stored” must not promise no admission metadata.

Service.AdmitUpload(ctx,verifiedCollector) returns zero retry seconds for admission, positive retry seconds for quota, or a sanitized unavailable error. Persistence is committed before the service returns success. HTTP owns rendering only. Existing source Vary/security headers stay in place; no-store on429/503. No new route/settings/CORS/auth behavior.
