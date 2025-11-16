<template>
  <div class="home-container">
    <!-- 头部 -->
    <header class="header">
      <h1>学生信息管理系统</h1>
    </header>
    
    <!-- 统计卡片 -->
    <div class="stats">
      <div class="stat-card">
        <h3>{{ totalStudents }}</h3>
        <p>学生总数</p>
      </div>
      <div class="stat-card">
        <h3>{{ maleStudents }}</h3>
        <p>男生人数</p>
      </div>
      <div class="stat-card">
        <h3>{{ femaleStudents }}</h3>
        <p>女生人数</p>
      </div>
    </div>
    
    <!-- 主体内容 -->
    <main class="main-content">
      <!-- 左侧操作面板 -->
      <section class="operations-panel">
        <h2>学生操作</h2>
        
        <div class="tab-buttons">
          <button 
            class="tab-button" 
            :class="{ active: activeTab === 'register' }"
            @click="activeTab = 'register'"
          >
            学生注册
          </button>
          <button 
            class="tab-button" 
            :class="{ active: activeTab === 'search' }"
            @click="activeTab = 'search'"
          >
            学生查询
          </button>
          <button 
            class="tab-button" 
            :class="{ active: activeTab === 'update' }"
            @click="activeTab = 'update'"
          >
            信息更新
          </button>
          <button 
            class="tab-button" 
            :class="{ active: activeTab === 'delete' }"
            @click="activeTab = 'delete'"
          >
            删除学生
          </button>
        </div>
        
        <!-- 消息提示 -->
        <div 
          class="message" 
          :class="messageType" 
          v-if="showMessage"
        >
          {{ messageText }}
        </div>
        
        <!-- 学生注册表单 -->
        <div class="tab-content" v-show="activeTab === 'register'">
          <div class="form-group">
            <label for="reg-student-id">学号 *</label>
            <input 
              type="text" 
              id="reg-student-id" 
              v-model="registerForm.studentId"
              placeholder="请输入4位学号" 
              maxlength="4"
            >
          </div>
          <div class="form-group">
            <label for="reg-name">姓名</label>
            <input 
              type="text" 
              id="reg-name" 
              v-model="registerForm.name"
              placeholder="请输入学生姓名"
            >
          </div>
          <div class="form-group">
            <label for="reg-sex">性别 *</label>
            <select id="reg-sex" v-model="registerForm.sex">
              <option value="">请选择性别</option>
              <option value="男">男</option>
              <option value="女">女</option>
            </select>
          </div>
          <div class="form-group">
            <label for="reg-class">班级 *</label>
            <input 
              type="text" 
              id="reg-class" 
              v-model="registerForm.class"
              placeholder="请输入班级"
            >
          </div>
          <button @click="registerStudent">注册学生</button>
        </div>
        
        <!-- 学生查询表单 -->
        <div class="tab-content" v-show="activeTab === 'search'">
          <div class="form-group">
            <label for="search-student-id">学号</label>
            <input 
              type="text" 
              id="search-student-id" 
              v-model="searchForm.studentId"
              placeholder="请输入学号"
            >
          </div>
          <button @click="searchStudent">查询学生</button>
          
          <div id="search-result" v-show="searchResult.studentId">
            <h3>查询结果</h3>
            <div class="result-card">
              <p><strong>学号:</strong> {{ searchResult.studentId }}</p>
              <p><strong>姓名:</strong> {{ searchResult.name }}</p>
              <p><strong>性别:</strong> {{ searchResult.sex }}</p>
              <p><strong>班级:</strong> {{ searchResult.class }}</p>
            </div>
          </div>
        </div>
        
        <!-- 学生信息更新表单 -->
        <div class="tab-content" v-show="activeTab === 'update'">
          <div class="form-group">
            <label for="update-student-id">学号 *</label>
            <input 
              type="text" 
              id="update-student-id" 
              v-model="updateForm.studentId"
              placeholder="请输入要更新的学生学号"
            >
          </div>
          <div class="form-group">
            <label for="update-name">姓名</label>
            <input 
              type="text" 
              id="update-name" 
              v-model="updateForm.name"
              placeholder="请输入新姓名（留空则不更新）"
            >
          </div>
          <div class="form-group">
            <label for="update-sex">性别</label>
            <select id="update-sex" v-model="updateForm.sex">
              <option value="">请选择性别（留空则不更新）</option>
              <option value="男">男</option>
              <option value="女">女</option>
            </select>
          </div>
          <div class="form-group">
            <label for="update-class">班级</label>
            <input 
              type="text" 
              id="update-class" 
              v-model="updateForm.class"
              placeholder="请输入新班级（留空则不更新）"
            >
          </div>
          <button @click="updateStudent">更新信息</button>
        </div>
        
        <!-- 学生删除表单 -->
        <div class="tab-content" v-show="activeTab === 'delete'">
          <div class="form-group">
            <label for="delete-student-id">学号 *</label>
            <input 
              type="text" 
              id="delete-student-id" 
              v-model="deleteForm.studentId"
              placeholder="请输入要删除的学生学号"
            >
          </div>
          <button class="delete" @click="deleteStudent">删除学生</button>
        </div>
      </section>
      
      <!-- 右侧学生列表面板 -->
      <section class="student-list-panel">
        <h2>学生列表</h2>
        
        <div class="search-controls">
          <!-- <input 
            type="text" 
            v-model="listSearch"
            placeholder="输入学号、姓名、性别或班级进行搜索"
            @keyup.enter="handleSearch"
          >
          <button @click="handleSearch">搜索</button>
          <button @click="clearSearch" v-if="listSearch" class="clear-btn">清空</button> -->
        </div>
        
        <table>
          <thead>
            <tr>
              <th>学号</th>
              <th>姓名</th>
              <th>性别</th>
              <th>班级</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="student in students" :key="student.studentId">
              <td>{{ student.studentId }}</td>
              <td>{{ student.name }}</td>
              <td>{{ student.sex }}</td>
              <td>{{ student.class }}</td>
            </tr>
          </tbody>
        </table>
        
        <div class="pagination">
          <button @click="prevPage" :disabled="currentPage === 1">上一页</button>
          <span>第 {{ currentPage }} 页，共 {{ totalPages }} 页</span>
          <button @click="nextPage" :disabled="currentPage === totalPages">下一页</button>
        </div>
      </section>
    </main>
    
    <!-- 底部 -->
    <footer class="footer">
      <p>学生信息管理系统</p>
    </footer>
  </div>
</template>

<script>
import axios from 'axios'
export default {
  name: 'Home',
  data() {
    return {
      // 活动标签页
      activeTab: 'register',
      
      // 消息提示
      showMessage: false,
      messageText: '',
      messageType: 'success', // 'success' 或 'error'
      
      // 统计信息
      totalStudents: 0,
      maleStudents: 0,
      femaleStudents: 0,
      
      // 注册表单
      registerForm: {
        studentId: '',
        name: '',
        sex: '',
        class: ''
      },
      
      // 查询表单
      searchForm: {
        studentId: ''
      },
      searchResult: {
        studentId: '',
        name: '',
        sex: '',
        class: ''
      },
      
      // 更新表单
      updateForm: {
        studentId: '',
        name: '',
        sex: '',
        class: ''
      },
      
      // 删除表单
      deleteForm: {
        studentId: ''
      },
      
      // 学生列表相关
      listSearch: '',
      students: [],
      currentPage: 1,
      pageSize: 10,
      totalPages: 1,
      totalStudentsCount: 0
    }
  },
  methods: {
    // 显示消息
    showMessageFunc(text, type = 'success') {
      this.messageText = text;
      this.messageType = type;
      this.showMessage = true;
      
      // 5秒后自动隐藏消息
      setTimeout(() => {
        this.showMessage = false;
      }, 5000);
    },
    
    // 注册学生
    registerStudent() {
      const token = localStorage.getItem('token');
      const requestData = new URLSearchParams()
      
      requestData.append('studentId', this.registerForm.studentId)
      requestData.append('name', this.registerForm.name)
      requestData.append('sex', this.registerForm.sex)
      requestData.append('class', this.registerForm.class)
      axios.post('http://localhost:8081/api/student/register',requestData, {
        headers: {
          'Authorization': `Bearer ${token}`
        }
      })
        .then(res => {
            if (res.data.code == 200) {
                // 清空表单
                this.registerForm = {
                    studentId: '',
                    name: '',
                    sex: '',
                    class: ''
                };
                this.showMessageFunc('注册成功', 'success')
                this.loadStudentList()
            }
           
        })
        .catch(err => {
            const errorMsg = err.response?.data?.msg || '注册失败，请稍后重试'
            this.showMessageFunc(errorMsg, 'error')
        })
    },
    
    // 查询学生
    searchStudent() {
      const token = localStorage.getItem('token')   
      axios.get('http://localhost:8081/api/student/search', {
        params: {
           studentId: this.searchForm.studentId
        },  
        headers: {
          'Authorization': `Bearer ${token}`
        }
      })
        .then(res => {
            if (res.data.code == 200){
                const mockStudent = {
                  studentId: res.data.data.studentId,
                  name: res.data.data.name,
                  sex: res.data.data.sex,
                  class: res.data.data.class,
                }
                this.searchResult = mockStudent;
                this.showMessageFunc('查询成功', 'success');
            }
        })
        .catch(err => {
            const errorMsg = err.response?.data?.msg || '查询失败，请稍后重试'
            this.showMessageFunc(errorMsg, 'error')
        })
    },
    
    // 更新学生信息
    updateStudent() {
        const token = localStorage.getItem('token');
        const requestData = new URLSearchParams() 
        requestData.append('studentId', this.updateForm.studentId)
        requestData.append('name', this.updateForm.name)
        requestData.append('sex', this.updateForm.sex)
        requestData.append('class', this.updateForm.class)
        axios.post('http://localhost:8081/api/student/update',requestData, {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        })
          .then(res => {
            if (res.data.code == 200){
                this.showMessageFunc('学生信息更新成功', 'success');
                this.updateForm = {
                    studentId: '',
                    name: '',
                    sex: '',
                    class: ''  
                }
                this.loadStudentList()
            }
          })
          .catch(err => {
            const errorMsg = err.response?.data?.msg || '更新失败，请稍后重试'
            this.showMessageFunc(errorMsg, 'error')
          })
    },
    
    // 删除学生
    deleteStudent() {
      const token = localStorage.getItem('token')
      axios.delete('http://localhost:8081/api/student/delete', {
            data: {
                studentId: this.deleteForm.studentId  
            },  
            headers: {
                'Authorization': `Bearer ${token}`
            }
        })
          .then(res => {
            if (res.data.code == 200){
                this.showMessageFunc('学生信息删除成功', 'success')
                this.deleteForm = {
                studentId: ''
                }
                this.loadStudentList()
            }  
          })
          .catch(err => {
            const errorMsg = err.response?.data?.msg || '删除失败，请稍后重试'
            this.showMessageFunc(errorMsg, 'error')   
          })
    },
    
    // 加载学生列表
    loadStudentList() {
        const token = localStorage.getItem('token');
        axios.get('http://localhost:8081/api/student/list', {
          params: {
            page: this.currentPage,
            pageSize: this.pageSize,
            // 添加搜索参数
            studentId: this.listSearch,
            name: this.listSearch,
            sex: this.listSearch,
            class: this.listSearch
          },
          headers: {
            'Authorization': `Bearer ${token}`
          }
        })
        .then(res => {
            if (res.data.code === 200) {
                this.students = res.data.data.studentList
                // 设置分页信息
                const pageInfo = res.data.data.page_action
                this.currentPage = pageInfo.page;
                this.totalPages = pageInfo.total_page;
                this.totalStudentsCount = pageInfo.total;
                // 更新统计信息
                this.totalStudents = this.totalStudentsCount;
                this.maleStudents = this.students.filter(s => s.sex === '男').length;
                this.femaleStudents = this.students.filter(s => s.sex === '女').length;
            }
        })
        .catch(error => {
          console.error('Error:', error)
          this.showMessageFunc('加载学生列表失败', 'error')
        });
    },
    
    // 处理搜索
    handleSearch() {
      this.loadStudentList();
    },
    
    // 清空搜索
    clearSearch() {
      this.listSearch = '';
      this.currentPage = 1;
      this.loadStudentList();
    },
    
    // 上一页
    prevPage() {
      if (this.currentPage > 1) {
        this.currentPage--;
        this.loadStudentList();
      }
    },
    
    // 下一页
    nextPage() {
      if (this.currentPage < this.totalPages) {
        this.currentPage++;
        this.loadStudentList();
      }
    }
  },
  mounted() {
    this.loadStudentList();
  }
}
</script>

<style scoped lang="less">
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
  font-family: 'Segoe UI', 'Microsoft YaHei', sans-serif;
}

.home-container {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  background-color: #f5f7fa;
  color: #333;
  line-height: 1.6;
}

/* 头部样式 */
.header {
  background: linear-gradient(135deg, #4b6cb7 0%, #182848 100%);
  color: white;
  padding: 30px 0;
  text-align: center;
  box-shadow: 0 4px 15px rgba(0, 0, 0, 0.1);
  
  h1 {
    font-size: 2.5rem;
    margin-bottom: 10px;
  }
  
  .subtitle {
    font-size: 1.2rem;
    opacity: 0.9;
  }
}

/* 统计卡片样式 */
.stats {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
  margin: 30px auto;
  max-width: 1200px;
  width: 100%;
  padding: 0 20px;
  
  .stat-card {
    background: white;
    border-radius: 10px;
    padding: 25px;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.05);
    text-align: center;
    
    h3 {
      font-size: 2.5rem;
      color: #4b6cb7;
      margin-bottom: 10px;
    }
    
    p {
      color: #666;
      font-size: 1rem;
    }
  }
}

/* 主体内容样式 */
.main-content {
  display: flex;
  flex: 1;
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;
  padding: 0 20px 20px;
}

.operations-panel {
  flex: 1;
  background: white;
  border-radius: 10px;
  padding: 25px;
  box-shadow: 0 4px 15px rgba(0, 0, 0, 0.05);
  margin-right: 30px;
  
  h2 {
    color: #2c3e50;
    margin-bottom: 20px;
    padding-bottom: 10px;
    border-bottom: 2px solid #f0f0f0;
  }
}

.tab-buttons {
  display: flex;
  margin-bottom: 20px;
  border-bottom: 1px solid #eee;
  
  .tab-button {
    padding: 12px 20px;
    background: none;
    border: none;
    cursor: pointer;
    font-size: 1rem;
    color: #666;
    transition: all 0.3s;
    border-bottom: 3px solid transparent;
    
    &.active {
      color: #4b6cb7;
      border-bottom: 3px solid #4b6cb7;
      font-weight: 600;
    }
    
    &:hover {
      color: #4b6cb7;
    }
  }
}

.form-group {
  margin-bottom: 20px;
  
  label {
    display: block;
    margin-bottom: 8px;
    font-weight: 500;
    color: #2c3e50;
  }
  
  input, select {
    width: 100%;
    padding: 12px 15px;
    border: 1px solid #ddd;
    border-radius: 6px;
    font-size: 1rem;
    transition: border 0.3s;
    
    &:focus {
      border-color: #4b6cb7;
      outline: none;
      box-shadow: 0 0 0 2px rgba(75, 108, 183, 0.2);
    }
  }
}

button {
  background: #4b6cb7;
  color: white;
  border: none;
  padding: 12px 20px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 1rem;
  font-weight: 500;
  transition: background 0.3s;
  width: 100%;
  
  &:hover {
    background: #3a5ca9;
  }
  
  &:disabled {
    background: #cccccc;
    cursor: not-allowed;
  }
  
  &.delete {
    background: #e74c3c;
    
    &:hover {
      background: #c0392b;
    }
  }
  
  &.clear-btn {
    background: #95a5a6;
    
    &:hover {
      background: #7f8c8d;
    }
  }
}

.message {
  padding: 15px;
  border-radius: 6px;
  margin-bottom: 20px;
  
  &.success {
    background-color: #d4edda;
    color: #155724;
    border: 1px solid #c3e6cb;
  }
  
  &.error {
    background-color: #f8d7da;
    color: #721c24;
    border: 1px solid #f5c6cb;
  }
}

.student-list-panel {
  flex: 2;
  background: white;
  border-radius: 10px;
  padding: 25px;
  box-shadow: 0 4px 15px rgba(0, 0, 0, 0.05);
  
  h2 {
    color: #2c3e50;
    margin-bottom: 20px;
    padding-bottom: 10px;
    border-bottom: 2px solid #f0f0f0;
  }
}

.search-controls {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
  
  input {
    flex: 1;
  }
  
  button {
    width: auto;
    padding: 12px 15px;
  }
}

table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 20px;
  
  th, td {
    padding: 15px;
    text-align: left;
    border-bottom: 1px solid #eee;
  }
  
  th {
    background-color: #f8f9fa;
    font-weight: 600;
    color: #2c3e50;
  }
  
  tr:hover {
    background-color: #f8f9fa;
  }
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  margin-top: 20px;
  gap: 10px;
  
  button {
    width: auto;
    padding: 8px 15px;
  }
}

.result-card {
  background: #f8f9fa;
  padding: 15px;
  border-radius: 6px;
  margin-top: 10px;
  
  p {
    margin-bottom: 8px;
    
    &:last-child {
      margin-bottom: 0;
    }
  }
}

/* 底部样式 */
.footer {
  text-align: center;
  padding: 20px;
  color: #666;
  border-top: 1px solid #eee;
  background-color: white;
  margin-top: 30px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .main-content {
    flex-direction: column;
  }
  
  .operations-panel {
    margin-right: 0;
    margin-bottom: 20px;
  }
  
  .stats {
    grid-template-columns: 1fr;
  }
  
  .tab-buttons {
    flex-wrap: wrap;
    
    .tab-button {
      flex: 1;
      min-width: 120px;
    }
  }
  
  .search-controls {
    flex-wrap: wrap;
    
    button {
      flex: 1;
    }
  }
}
</style>