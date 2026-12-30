# Data/config model

No database changes. TrustedOrigin is a canonical HTTP(S) scheme/ASCII hostname or IP/effective port string. Set stores unique canonical origins privately and is configured only when nonempty. Request Origin is a single field value, distinct from absent/present-empty/multiple values. Fetch-site metadata is one exact recognized token or unavailable. None of these values establishes collector identity.

Config.TrustedOrigins is parsed from the required list; errors omit raw values. Both services receive equivalent canonical public-origin sets. Invalid construction fails before serving.
