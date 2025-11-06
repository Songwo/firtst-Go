import { defineStore } from "pinia";

export const TokenDataStore = defineStore('tokenData',{
    state:()=>({
        token:'',
    }),
    actions:{
        setToken(token){
            this.token = token
        }
    },
    getters:{
        getToken:state=>state.token
    }
})