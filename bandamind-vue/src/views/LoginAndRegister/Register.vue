<template>
  <div class="auth-container">
    <div class="auth-card">
      <div class="auth-header">
        <h2 class="auth-title">创建账户</h2>
        <p class="auth-subtitle">注册新用户</p>
      </div>

      <!-- 增加表单验证规则绑定 -->
      <el-form 
        ref="registerFormRef" 
        :model="registerForm" 
        :rules="registerRules"
        class="auth-form"
        label-position="left"
      >
        <el-form-item prop="userName">
          <el-input 
            v-model="registerForm.userName" 
            placeholder="请输入用户名" 
            prefix-icon="el-icon-user"
            size="medium"
            clearable
          ></el-input>
        </el-form-item>
        
        <el-form-item prop="loginName">
          <el-input 
            v-model="registerForm.loginName" 
            placeholder="请输入账号（手机号）" 
            prefix-icon="el-icon-mobile"
            size="medium"
            clearable
          ></el-input>
        </el-form-item>
        
        <el-form-item prop="password">
          <el-input 
            v-model="registerForm.password" 
            placeholder="请输入密码（至少6位）" 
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
            @click="handleRegister"
            :loading="loading"
          >
            {{ loading ? '注册中...' : '注册' }}
          </el-button>
        </el-form-item>
      </el-form>

      <div class="auth-footer">
        <span>已有账户？</span>
        <router-link to="/" class="auth-link">立即登录</router-link>
      </div>
    </div>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'Register',
  data() {
    // 手机号验证规则
    const validatePhone = (rule, value, callback) => {
      const reg = /^1[3-9]\d{9}$/
      if (!value) {
        return callback(new Error('请输入账号'))
      } else if (!reg.test(value)) {
        return callback(new Error('请输入正确的手机号'))
      } else {
        callback()
      }
    }

    // 密码验证规则
    const validatePassword = (rule, value, callback) => {
      if (!value) {
        return callback(new Error('请输入密码'))
      } else if (value.length < 6) {
        return callback(new Error('密码长度不能少于6位'))
      } else {
        callback()
      }
    }

    return {
      loading: false,
      registerForm: {
        userName: '',
        loginName: '',
        password: ''
      },
      // 表单验证规则
      registerRules: {
        userName: [
          { required: true, message: '请输入用户名', trigger: 'blur' },
          { min: 2, max: 10, message: '用户名长度在2-10个字符之间', trigger: 'blur' }
        ],
        loginName: [
          { validator: validatePhone, trigger: 'blur' }
        ],
        password: [
          { validator: validatePassword, trigger: 'blur' }
        ]
      }
    }
  },
  methods: {
    handleRegister() {
      // 先进行表单验证
      this.$refs.registerFormRef.validate((valid) => {
        if (!valid) return

        this.loading = true
        // console.log('注册信息:', this.registerForm)
        
        // 创建请求数据，映射字段名到后端接口
        const requestData = new URLSearchParams()
        requestData.append('name', this.registerForm.userName)
        requestData.append('telephone', this.registerForm.loginName)
        requestData.append('password', this.registerForm.password)
        
        const api = 'http://localhost:8081/api/auth/register'
        
        // 使用axios发送请求
        axios.post(api, requestData, {
          headers: {
            'Content-Type': 'application/x-www-form-urlencoded'
          }
        })
          .then(res => {
            // console.log('响应对象 res：', res);
            this.loading = false
            // 检查响应状态码
            if (res.data.code ===200) {
              this.$message.success(res.data.msg || '注册成功，即将跳转到登录页')
              // 延迟跳转，让用户看到成功提示
              setTimeout(() => {
                this.$router.push('/')
              }, 1500)
            } 
          })
          .catch(err => {
            this.loading = false
            // 显示后端返回的错误信息或默认提示
            const errorMsg = err.response?.data?.msg || '注册失败，请稍后重试'
            this.$message.error(errorMsg)
            console.error('注册错误:', err)
          })
      })
    }
  }
}
</script>

<style scoped>
/* 样式保持不变 */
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