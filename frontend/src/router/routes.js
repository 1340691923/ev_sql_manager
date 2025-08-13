// ElasticView插件路由配置文件 - 定义插件的页面路由结构
// 根据ElasticView插件开发规范，路由配置需要与plugin.json中的frontend_routes保持一致

import pluginJson from '../../../plugin.json' // 导入插件配置文件，获取插件别名

// 导出路由配置数组 - ElasticView插件的页面路由定义
export const routes = [
  {
    // 插件根路径 - 必须以插件别名作为根路径，确保在ElasticView系统中的路由唯一性
    path: `/${pluginJson.plugin_alias}`, // 根据plugin.json中的plugin_alias动态生成
    component: ()=>import("@/layouts/Layout.vue"), // 懒加载默认布局组件，提供统一的页面结构
    // 子路由配置 - 插件的具体功能页面
    children: [
      {
        // SQL面板页面路由 - SQL执行和管理功能
        path: 'sql-panel',                                 // 路由路径，对应plugin.json中的frontend_routes配置
        component: ()=>import('@/views/sql_panel/index.vue'), // 懒加载SQL面板页面组件
        name: 'sql-panel',                                 // 路由名称，用于编程式导航
        meta: {
          title: 'SQL执行面板',  // 页面标题，展示插件的SQL执行能力
          icon: 'el-icon-edit'  // 页面图标，使用Element Plus图标
        }
      },
      {
        // MySQL监控页面路由 - MySQL性能监控功能
        path: 'mysql-metrics',                             // 路由路径，对应plugin.json中的frontend_routes配置
        component: ()=>import('@/views/mysql_metrics/index.vue'), // 懒加载MySQL监控页面组件
        name: 'mysql-metrics',                             // 路由名称，用于编程式导航
        meta: {
          title: 'MySQL监控',   // 页面标题，展示插件的MySQL监控能力
          icon: 'el-icon-monitor'  // 页面图标，使用Element Plus图标
        }
      },
      {
        path: 'sql_query',
        name: 'sql_query',
        component: () => import('@/views/sql_query/index.vue'),
        meta: {
          title: 'SQL查询',
          icon: 'el-icon-search'  // 页面图标，使用Element Plus图标
        }
      }
    ]
  }
]

// 默认导出路由配置 - 供router/index.js使用
export default routes
