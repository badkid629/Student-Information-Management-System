// router/index.js
import Vue from 'vue'
import VueRouter from 'vue-router'
import Login from "@/views/LoginAndRegister/Login.vue";
import Register from "@/views/LoginAndRegister/Register.vue";
import Home from "@/views/home/Home.vue";
Vue.use(VueRouter)

const routes = [
    {
        path: '/',
        name: 'Login',
        component: Login
    },
    {
        path: '/register',
        name: 'Register',
        component: Register
    },
    {
        path: '/home',
        name: 'Home',
        component: Home
    }
]

const router = new VueRouter({
    mode: 'hash',
    routes
})

export default router