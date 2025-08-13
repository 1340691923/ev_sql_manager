// ElasticView SDK工具 - 提供安全的SDK调用封装
// 包含错误处理和降级方案，确保插件在各种环境下都能正常工作

import { sdk } from '@elasticview/plugin-sdk'

// SDK初始化状态检查
let sdkInitialized = false
let sdkCheckAttempts = 0
const MAX_CHECK_ATTEMPTS = 10

/**
 * 检查SDK是否已正确初始化
 * @returns {boolean} SDK是否已初始化
 */
const checkSDKInitialization = () => {
  if (sdkInitialized) return true
  
  try {
    // 检查SDK对象是否存在且具有基本结构
    if (sdk && typeof sdk === 'object') {
      // 检查关键方法是否存在
      const hasRequiredMethods = typeof sdk.IsMobile === 'function' || 
                                typeof sdk.isDarkTheme === 'function' ||
                                typeof sdk.getLayoutSize === 'function'
      
      if (hasRequiredMethods) {
        sdkInitialized = true
        return true
      }
    }
    
    // 如果SDK未初始化，尝试延迟检查
    if (sdkCheckAttempts < MAX_CHECK_ATTEMPTS) {
      sdkCheckAttempts++
      setTimeout(() => {
        checkSDKInitialization()
      }, 100 * sdkCheckAttempts) // 递增延迟
    }
    
    return false
  } catch (error) {
    console.warn('SDK初始化检查失败:', error)
    return false
  }
}

/**
 * 安全的SDK调用包装器
 * @param {Function} sdkMethod - SDK方法
 * @param {Function} fallback - 降级方法
 * @param {string} methodName - 方法名称（用于日志）
 * @returns {any} 方法执行结果
 */
const safeSDKCall = (sdkMethod, fallback, methodName = 'unknown') => {
  try {
    // 首先检查SDK是否已初始化
    if (!checkSDKInitialization()) {
      console.warn(`SDK未初始化，${methodName} 方法使用降级方案`)
      return fallback()
    }
    
    // 检查SDK对象和方法是否存在
    if (sdk && typeof sdk === 'object' && typeof sdkMethod === 'function') {
      return sdkMethod()
    }
    
    console.warn(`SDK方法 ${methodName} 不可用，使用降级方案`)
    return fallback()
  } catch (error) {
    console.warn(`SDK方法 ${methodName} 调用失败，使用降级方案:`, error)
    return fallback()
  }
}

/**
 * 检测是否为移动设备
 * @returns {boolean} 是否为移动设备
 */
export const isMobile = () => {
  return safeSDKCall(
    () => {
      // 额外的安全检查
      if (sdk && sdk.IsMobile && typeof sdk.IsMobile === 'function') {
        return sdk.IsMobile()
      }
      throw new Error('IsMobile method not available')
    },
    () => {
      // 降级到浏览器原生检测
      const userAgent = navigator.userAgent.toLowerCase()
      const isMobileDevice = /android|webos|iphone|ipad|ipod|blackberry|iemobile|opera mini/i.test(userAgent)
      const isSmallScreen = window.innerWidth <= 768
      return isMobileDevice || isSmallScreen
    },
    'IsMobile'
  )
}

/**
 * 检测是否为深色主题
 * @returns {boolean} 是否为深色主题
 */
export const isDarkTheme = () => {
  return safeSDKCall(
    () => {
      // 额外的安全检查
      if (sdk && sdk.isDarkTheme && typeof sdk.isDarkTheme === 'function') {
        return sdk.isDarkTheme()
      }
      throw new Error('isDarkTheme method not available')
    },
    () => window.matchMedia('(prefers-color-scheme: dark)').matches,
    'isDarkTheme'
  )
}

/**
 * 获取布局尺寸
 * @returns {string} 布局尺寸
 */
export const getLayoutSize = () => {
  return safeSDKCall(
    () => {
      // 额外的安全检查
      if (sdk && sdk.getLayoutSize && typeof sdk.getLayoutSize === 'function') {
        return sdk.getLayoutSize()
      }
      throw new Error('getLayoutSize method not available')
    },
    () => {
      const width = window.innerWidth
      if (width <= 768) return 'small'
      if (width <= 1200) return 'medium'
      return 'large'
    },
    'getLayoutSize'
  )
}

/**
 * 获取插件配置
 * @returns {object} 插件配置
 */
export const getPluginConfig = () => {
  return safeSDKCall(
    () => {
      if (sdk && sdk.getPluginConfig && typeof sdk.getPluginConfig === 'function') {
        return sdk.getPluginConfig()
      }
      throw new Error('getPluginConfig method not available')
    },
    () => ({}),
    'getPluginConfig'
  )
}

/**
 * 显示消息
 * @param {string} message - 消息内容
 * @param {string} type - 消息类型
 */
export const showMessage = (message, type = 'info') => {
  safeSDKCall(
    () => {
      if (sdk && sdk.showMessage && typeof sdk.showMessage === 'function') {
        return sdk.showMessage(message, type)
      }
      throw new Error('showMessage method not available')
    },
    () => {
      // 降级到浏览器原生alert
      if (type === 'error') {
        console.error(message)
      } else {
        console.log(message)
      }
    },
    'showMessage'
  )
}

/**
 * 导航到指定路由
 * @param {string} path - 路由路径
 */
export const navigateTo = (path) => {
  safeSDKCall(
    () => {
      if (sdk && sdk.navigateTo && typeof sdk.navigateTo === 'function') {
        return sdk.navigateTo(path)
      }
      throw new Error('navigateTo method not available')
    },
    () => {
      // 降级到浏览器原生导航
      window.location.href = path
    },
    'navigateTo'
  )
}

/**
 * 检查SDK是否可用
 * @returns {boolean} SDK是否可用
 */
export const isSDKAvailable = () => {
  return sdkInitialized && sdk && typeof sdk === 'object'
}

/**
 * 获取SDK版本信息
 * @returns {string} SDK版本
 */
export const getSDKVersion = () => {
  return safeSDKCall(
    () => {
      if (sdk && sdk.version) {
        return sdk.version
      }
      throw new Error('version not available')
    },
    () => 'unknown',
    'version'
  )
}

/**
 * 强制重新检查SDK初始化状态
 */
export const forceSDKCheck = () => {
  sdkInitialized = false
  sdkCheckAttempts = 0
  return checkSDKInitialization()
} 