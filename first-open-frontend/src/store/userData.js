import { defineStore } from "pinia";

export const UserDataStore = defineStore('userData',{
    state:()=>({
        userInfo:{
            id:'',
            name:'',
        },
    }),
    actions:{
        setUserInfo(userInfo){
            this.userInfo = userInfo
        }
    },
    getters:{
        getUserInfo:state=>state.userInfo
    }
})
