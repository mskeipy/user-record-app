window.AppAPI = (function(){
  const base = '/api';
  const headers = () => ({
    'Content-Type': 'application/json',
    'Accept': 'application/json',
    ...(localStorage.getItem('token')? { 'Authorization': 'Bearer '+localStorage.getItem('token') }: {})
  });

  async function http(method, url, body){
    const res = await fetch(base+url, {
      method,
      headers: headers(),
      body: body? JSON.stringify(body): undefined,
    });

    // Parse JSON robustly (without consuming body twice)
    let json = null;
    try { json = await res.clone().json(); } catch { /* not json or invalid */ }
    let text = '';
    if (json == null) {
      try { text = await res.text(); json = text ? JSON.parse(text) : {}; } catch { json = {}; }
    }

    if(!res.ok){
      const apiErr = json?.error || {};
      const arrErr = Array.isArray(apiErr.errors) ? apiErr.errors : (Array.isArray(json?.errors) ? json.errors : []);
      let msg = (arrErr[0]?.message)
        || apiErr?.message
        || json?.message
        || '';
      if (!msg) {
        const raw = (text && typeof text === 'string') ? text.trim() : '';
        msg = raw || res.statusText || `HTTP ${res.status}`;
      }
      throw new Error(msg);
    }

    return (json && json.data !== undefined) ? json.data : (json ?? {});
  }

  return {
    // Auth
    async register(payload){ return http('POST', '/auth/register', payload); },
    async login(payload){
      const d = await http('POST', '/auth/login', payload);
      const token = d?.token ?? d?.data?.token;
      if(!token){ throw new Error('Missing token in response'); }
      return token;
    },

    // Users
    async listUsers({page=1,size=20}={}){ return http('GET', `/user?page=${page}&size=${size}`); },
    async createUser(payload){ return http('POST', '/user', payload); },
    async updateUser(id, payload){ return http('PUT', `/user/${id}`, payload); },
    async deleteUser(id){ return http('DELETE', `/user/${id}`); },

    // Logs (current user)
    async listMyLogs({ from='', to='', event='', limit=20, page_token='' }={}){
      const qs = new URLSearchParams();
      if(from) qs.set('from', from);
      if(to) qs.set('to', to);
      if(event) qs.set('event', event);
      if(limit) qs.set('limit', String(limit));
      if(page_token) qs.set('page_token', page_token);
      const url = '/user-log' + (qs.toString()? ('?'+qs.toString()) : '');
      return http('GET', url);
    },
  }
})();


