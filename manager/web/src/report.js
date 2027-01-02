export function reportQuery(siteID, days) {
  const id = String(siteID ?? '').trim();
  if (!/^[1-9]\d{0,18}$/.test(id) || BigInt(id) > BigInt(Number.MAX_SAFE_INTEGER)) {
    throw new Error('请输入有效的站点 ID');
  }
  if (!Number.isInteger(days) || days < 1 || days > 90) {
    throw new Error('查询范围必须为 1–90 天');
  }
  return '/api/v1/publication/report?' + new URLSearchParams({site_id: id, days: String(days)});
}

const errors = {
  400: '查询参数无效',
  401: '管理员令牌无效',
  403: '当前来源无权访问报表',
  404: '站点不存在，或报表 API 尚未启用',
  503: '报表暂不可用',
};

const counters = ['total', 'observed', 'missing', 'unavailable', 'other'];
function validCounts(value, latest = false) {
  const keys = latest ? [...counters, 'unchecked'] : counters;
  return value && keys.every(k => Number.isSafeInteger(value[k]) && value[k] >= 0) &&
    keys.slice(1).reduce((sum, k) => sum + value[k], 0) === value.total;
}

export function validateReport(data, siteID, days) {
  // API uses int64 numeric IDs; JSON numbers outside JS safe range cannot
  // be verified precisely. Fail closed instead of displaying another site.
  if (!data || !Number.isSafeInteger(data.site_id) ||
      String(data.site_id) !== String(siteID).trim() ||
      typeof data.domain !== 'string' || !data.domain ||
      typeof data.as_of !== 'string' || !Number.isFinite(Date.parse(data.as_of)) ||
      !validCounts(data.latest, true) || !Array.isArray(data.trend) || data.trend.length !== days ||
      data.trend.some((row, i) => !validCounts(row) ||
        row.day !== new Date(Date.parse(data.as_of.slice(0,10) + 'T00:00:00Z') - (days-1-i)*86400000).toISOString().slice(0,10))) {
    throw new Error('报表返回格式异常');
  }
  return data;
}

export async function fetchReport(siteID, days, token, signal, fetcher = fetch) {
  if (typeof token !== 'string' || token.length < 32 || /\s/.test(token)) {
    throw new Error('请输入至少 32 位的管理员令牌');
  }
  const query = reportQuery(siteID, days);
  let response;
  try {
    response = await fetcher(query, {
      method: 'GET',
      headers: {Authorization: 'Bearer ' + token, Accept: 'application/json'},
      cache: 'no-store',
      credentials: 'same-origin',
      redirect: 'error',
      signal,
    });
  } catch (error) {
    if (signal?.aborted) throw error;
    throw new Error('无法连接本地报表服务');
  }
  if (!response.ok) throw new Error(errors[response.status] || '报表请求失败');
  return validateReport(await response.json(), siteID, days);
}
