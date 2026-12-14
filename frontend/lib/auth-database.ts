import { Pool } from 'pg'
import { authDependencyLogger } from '@/lib/dependency-logging'

/** Restricted auth role; this pool never authorizes access to collection tables. */
export const authPool = new Pool({ connectionString: process.env.BETTER_AUTH_DATABASE_URL })

// pg has already removed the failed idle client; do not forward its Error/client
// to Node's uncaught-error path, where database diagnostics can expose private data.
authPool.on('error', () => authDependencyLogger.log('error'))
