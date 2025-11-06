import axios from 'axios'
import { TokenDataStore } from '@/store/tokenData.js'

const tokenState = TokenDataStore()

const instance = axios.create({
    baseURL: 'http://localhost:6001',
    timeout: 10000,
    withCredentials: true,
})
// 请求拦截器
instance.interceptors.request.use(
    (config) => {
        const token = tokenState.getToken
        console.log("request.js:" + token)
        if (token) {
            config.headers['Authorization'] = `Bearer ${token}`
        }
        return config
    },
    (error) => {
        return Promise.reject(error)
    }
)
// 响应拦截器
instance.interceptors.response.use(
    (response) => {
        return response
    },
    (error) => {
        return Promise.reject(error)
    }
)


export default instance