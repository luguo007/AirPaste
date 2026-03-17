/**
 * 系统状态 API — v1.2
 * GET /api/system/status
 */

import type { SystemStatus, ApiError } from '../types';

const BASE_URL = '';

export async function getSystemStatus(): Promise<SystemStatus> {
    const res = await fetch(`${BASE_URL}/api/system/status`);
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    return res.json();
}
