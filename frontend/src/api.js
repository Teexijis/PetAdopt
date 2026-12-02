import axios from 'axios';
export const TOKEN_KEY = 'petadopt.token';
const client = axios.create({baseURL:'/api',timeout:15000});
client.interceptors.request.use(config=>{const token=localStorage.getItem(TOKEN_KEY);if(token) config.headers.Authorization=`Bearer ${token}`;return config;});
client.interceptors.response.use(r=>r.data,e=>{if(e.response?.status===401 && !e.config?.url?.startsWith('/account/auth/')){localStorage.removeItem(TOKEN_KEY);window.dispatchEvent(new Event('petadopt:logout'));}return Promise.reject(e);});
export const errorText=e=>e.response?.data?.message || (e.code==='ECONNABORTED'?'Сервер не ответил вовремя.':e.response ? `Ошибка HTTP ${e.response.status}`:'Не удалось связаться с сервером. Проверьте запуск микросервисов.');
export const api={
 login:data=>client.post('/account/auth/login',data), register:data=>client.post('/account/auth/register',data), profile:()=>client.get('/account/users/me'),
 animals:()=>client.get('/adoption/animals'), animal:id=>client.get(`/adoption/animals/${id}`), addAnimal:animal=>client.post('/adoption/animals',{animal}), updateAnimal:(id,animal)=>client.put(`/adoption/animals/${id}`,{animal}),
 apply:request=>client.post('/adoption/applications',{request}), requests:admin=>client.get(admin?'/adoption/applications':'/adoption/applications/my'), request:id=>client.get(`/adoption/applications/${id}`), decide:(id,action)=>client.post(`/adoption/applications/${id}/${action}`),
 notifications:()=>client.get('/notification/notifications'), unread:()=>client.get('/notification/notifications/unread-count'), readAll:()=>client.patch('/notification/notifications/read-all')
};
