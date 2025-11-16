<template>
  <div class="auth-container">
    <div class="auth-card">
      <div class="auth-header">
        <h2 class="auth-title">欢迎回来</h2>
        <p class="auth-subtitle">请登录您的账户</p>
      </div>

      <el-form ref="loginForm" :model="loginForm" class="auth-form">
        <el-form-item>
          <el-input 
            v-model="loginForm.loginName" 
            placeholder="请输入账号" 
            prefix-icon="el-icon-user"
            size="medium"
            clearable
          ></el-input>
        </el-form-item>
        
        <el-form-item>
          <el-input 
            v-model="loginForm.password" 
            placeholder="请输入密码" 
            type="password" 
            prefix-icon="el-icon-lock"
            size="medium"
            show-password
          ></el-input>
        </el-form-item>
        
        <el-form-item>
          <el-button 
            type="primary" 
            class="auth-button" 
            @click="handleLogin"
            :loading="loading"
          >
            {{ loading ? '登录中...' : '登录' }}
          </el-button>
        </el-form-item>
      </el-form>

      <div class="auth-footer">
        <span>还没有账户？</span>
        <router-link to="/register" class="auth-link">立即注册</router-link>
      </div>
    </div>
  </div>
</template>

<script>
import axios from 'axios'
export default {
  name: 'Login',
  data() {
    return {
      loading: false,
      loginForm: {
        loginName: '',
        password: ''
      }
    }
  },
  methods: {
    handleLogin() {
      if (!this.loginForm.loginName || !this.loginForm.password) {
        this.$message.error('请输入账号和密码')
        return
      }

      this.loading = true
      // console.log('登录信息:', this.loginForm)
      
      const requestData = new URLSearchParams()
      requestData.append('telephone', this.loginForm.loginName)
      requestData.append('password', this.loginForm.password)
      // API调用
      const api = 'http://localhost:8081/api/auth/login'
      axios.post(api, requestData, {
 
      })
        .then(res =>{
           // console.log('响应对象 res：', res)
           
           this.loading = false
           if (res.data.code ===200) {
                this.$message.success(res.data.msg || '登录成功')
                localStorage.setItem('token', res.data.data.token)
                setTimeout(() => {
                this.$router.push('/Home')
                }, 1500)
            }  
        })
        .catch(err =>{
           this.loading = false
           const errorMsg = err.response?.data?.msg || '注册失败，请稍后重试'
           this.$message.error(errorMsg)
           console.error('登录错误:', err)
        })
    }
  }
}
</script>

<style scoped>
.auth-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
}

.auth-card {
  background: white;
  border-radius: 15px;
  padding: 40px;
  width: 100%;
  max-width: 400px;
  box-shadow: 0 15px 35px rgba(0, 0, 0, 0.1);
  animation: slideUp 0.5s ease;
}

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.auth-header {
  text-align: center;
  margin-bottom: 30px;
}

.auth-title {
  color: #333;
  font-size: 28px;
  font-weight: 600;
  margin-bottom: 8px;
}

.auth-subtitle {
  color: #666;
  font-size: 14px;
}

.auth-form {
  margin-bottom: 20px;
}

.auth-button {
  width: 100%;
  height: 45px;
  border-radius: 8px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  font-size: 16px;
  font-weight: 500;
  margin-top: 10px;
}

.auth-footer {
  text-align: center;
  color: #666;
  font-size: 14px;
  padding-top: 20px;
  border-top: 1px solid #eee;
}

.auth-link {
  color: #667eea;
  text-decoration: none;
  font-weight: 500;
  margin-left: 5px;
}

.auth-link:hover {
  text-decoration: underline;
}

/* 响应式设计 */
@media (max-width: 480px) {
  .auth-card {
    padding: 30px 20px;
    margin: 10px;
  }
}
</style>