<template>
  <div>
    <div class="tools-box">
      <div>
        <span v-if="title">{{ title }}</span>
      </div>
      <div class="tools-list">
        <span class="aides" style="margin-right: 1rem" @click="formatSql">
          <el-icon><Edit /></el-icon>
          美化
        </span>
        <span class="aides" @click="copy">
          <el-icon><DocumentCopy /></el-icon>
          复制
        </span>
      </div>
    </div>

    <div id="container" ref="container" :style="{'min-height':`${height}px`,'width':'100%','max-height':'400px'}"></div>
  </div>
</template>

<script setup lang="ts">
import * as monaco from 'monaco-editor'
import { format } from 'sql-formatter'
// @ts-ignore
import { language as sqlLanguage } from 'monaco-editor/esm/vs/basic-languages/sql/sql.js';

import editorWorker from "monaco-editor/esm/vs/editor/editor.worker?worker";
import {sdk} from "@elasticview/plugin-sdk";

import { onMounted, onBeforeUnmount, ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Edit, DocumentCopy } from '@element-plus/icons-vue'

// 定义组件属性
interface Props {
  read?: boolean
  title?: string
  value?: string
  pointOut?: Array<{
    caption: string
    value: string
    score: number
  }>
  height?: string
  fontSize?: string
  language?: string
  databases?: Array<{
    name: string
    tables?: Array<{
      name: string
      columns?: Array<{
        name: string
        dataType: string
      }>
    }>
  }>
}

const props = withDefaults(defineProps<Props>(), {
  read: false,
  title: '',
  value: '',
  pointOut: () => [],
  height: '400',
  fontSize: '14',
  language: 'sql'
})

const getTheme = computed(()=>{
  return sdk.isDarkTheme() ?"vs-dark":"vs"
})


// 定义emit
const emit = defineEmits(['update:value', 'mounted'])

// 编辑器实例
let editor: monaco.editor.IStandaloneCodeEditor | null = null

// 自动完成提供程序注册句柄
let completionProvider: monaco.IDisposable | null = null

// 编辑器容器ref
const container = ref<HTMLElement>()

// 编辑器内容副本
const codesCopy = ref(props.value)

// 分析SQL上下文
const analyzeContext = (lineContent: string, column: number): { type: 'database' | 'table' | 'column' | 'general', tableName?: string, databaseName?: string } => {
  // 获取光标位置之前的文本
  const beforeCursor = lineContent.substring(0, column - 1)
  
  // 分析最近的SQL语句结构
  const words = beforeCursor.trim().split(/\s+/)
  
  // 检查是否在FROM子句中
  const fromIndex = words.findIndex(word => word.toUpperCase() === 'FROM')
  if (fromIndex !== -1 && fromIndex < words.length - 1) {
    // 在FROM之后，可能是表名
    return { type: 'table' }
  }
  
  // 检查是否在SELECT子句中
  const selectIndex = words.findIndex(word => word.toUpperCase() === 'SELECT')
  if (selectIndex !== -1) {
    // 在SELECT之后，可能是字段名
    return { type: 'column' }
  }
  
  // 检查是否在JOIN子句中
  const joinIndex = words.findIndex(word => word.toUpperCase().includes('JOIN'))
  if (joinIndex !== -1 && joinIndex < words.length - 1) {
    // 在JOIN之后，可能是表名
    return { type: 'table' }
  }
  
  // 检查是否在点号后面
  const lastDotIndex = beforeCursor.lastIndexOf('.')
  if (lastDotIndex !== -1) {
    const beforeDot = beforeCursor.substring(0, lastDotIndex).trim()
    const parts = beforeDot.split(/\s+/)
    const lastPart = parts[parts.length - 1]
    
    if (lastPart) {
      // 检查是否是数据库名（在数据库.后面应该提示表名）
      if (props.databases) {
        const isDatabase = props.databases.some(db => db.name === lastPart)
        if (isDatabase) {
          return { type: 'table', databaseName: lastPart }
        }
      }
      
      // 检查是否是表名（在表名.后面应该提示字段名）
      if (props.databases) {
        for (const db of props.databases) {
          if (db.tables) {
            const isTable = db.tables.some(table => table.name === lastPart)
            if (isTable) {
              return { type: 'column', tableName: lastPart }
            }
          }
        }
      }
      
      // 如果都不是，默认当作表名处理
      return { type: 'column', tableName: lastPart }
    }
  }
  
  // 检查是否在USE语句中
  const useIndex = words.findIndex(word => word.toUpperCase() === 'USE')
  if (useIndex !== -1 && useIndex < words.length - 1) {
    // 在USE之后，可能是数据库名
    return { type: 'database' }
  }
  
  // 检查是否在CREATE TABLE语句中
  const createIndex = words.findIndex(word => word.toUpperCase() === 'CREATE')
  const tableIndex = words.findIndex(word => word.toUpperCase() === 'TABLE')
  if (createIndex !== -1 && tableIndex !== -1 && tableIndex > createIndex) {
    // 在CREATE TABLE之后，可能是表名
    return { type: 'table' }
  }
  
  // 默认情况
  return { type: 'general' }
}

// 自定义SQL关键字和函数
const sqlKeywords = [
  'SELECT', 'FROM', 'WHERE', 'INSERT', 'UPDATE', 'DELETE', 'CREATE', 'DROP', 'ALTER',
  'TABLE', 'DATABASE', 'INDEX', 'VIEW', 'TRIGGER', 'PROCEDURE', 'FUNCTION', 'CURSOR',
  'JOIN', 'LEFT', 'RIGHT', 'INNER', 'OUTER', 'ON', 'AND', 'OR', 'NOT', 'IN', 'EXISTS',
  'BETWEEN', 'LIKE', 'IS', 'NULL', 'ORDER', 'BY', 'GROUP', 'HAVING', 'LIMIT', 'OFFSET',
  'DISTINCT', 'AS', 'UNION', 'ALL', 'CASE', 'WHEN', 'THEN', 'ELSE', 'END', 'IF',
  'COUNT', 'SUM', 'AVG', 'MAX', 'MIN', 'DISTINCT', 'TOP', 'PERCENT', 'WITH', 'RECURSIVE'
]

const sqlFunctions = [
  'COUNT', 'SUM', 'AVG', 'MAX', 'MIN', 'CONCAT', 'SUBSTRING', 'LENGTH', 'UPPER', 'LOWER',
  'TRIM', 'LTRIM', 'RTRIM', 'REPLACE', 'REVERSE', 'REPEAT', 'SPACE', 'STRCMP', 'LOCATE',
  'INSTR', 'POSITION', 'CHAR_LENGTH', 'BIT_LENGTH', 'OCTET_LENGTH', 'HEX', 'UNHEX',
  'BIN', 'OCT', 'CONV', 'ASCII', 'ORD', 'CHAR', 'ELT', 'FIELD', 'FIND_IN_SET',
  'MAKE_SET', 'EXPORT_SET', 'LOAD_FILE', 'UUID', 'UUID_SHORT', 'RAND', 'RANDOM',
  'ROUND', 'CEIL', 'CEILING', 'FLOOR', 'TRUNCATE', 'ABS', 'SIGN', 'MOD', 'POW',
  'POWER', 'SQRT', 'EXP', 'LN', 'LOG', 'LOG10', 'LOG2', 'SIN', 'COS', 'TAN',
  'ASIN', 'ACOS', 'ATAN', 'ATAN2', 'COT', 'DEGREES', 'RADIANS', 'PI', 'CRC32',
  'MD5', 'SHA1', 'SHA2', 'AES_ENCRYPT', 'AES_DECRYPT', 'COMPRESS', 'UNCOMPRESS',
  'ENCODE', 'DECODE', 'PASSWORD', 'OLD_PASSWORD', 'ENCRYPT', 'DES_ENCRYPT',
  'DES_DECRYPT', 'ENCRYPT', 'DECRYPT', 'STATEMENT_DIGEST', 'STATEMENT_DIGEST_TEXT',
  'NOW', 'CURDATE', 'CURTIME', 'CURRENT_DATE', 'CURRENT_TIME', 'CURRENT_TIMESTAMP',
  'LOCALTIME', 'LOCALTIMESTAMP', 'UNIX_TIMESTAMP', 'FROM_UNIXTIME', 'SEC_TO_TIME',
  'TIME_TO_SEC', 'TO_DAYS', 'FROM_DAYS', 'DAYOFWEEK', 'DAYOFMONTH', 'DAYOFYEAR',
  'MONTH', 'DAYNAME', 'MONTHNAME', 'QUARTER', 'WEEK', 'YEAR', 'HOUR', 'MINUTE',
  'SECOND', 'MICROSECOND', 'EXTRACT', 'TIME_TO_SEC', 'SEC_TO_TIME', 'TO_DAYS',
  'FROM_DAYS', 'DATE_FORMAT', 'TIME_FORMAT', 'GET_FORMAT', 'STR_TO_DATE',
  'DATE_ADD', 'DATE_SUB', 'ADDDATE', 'SUBDATE', 'ADDTIME', 'SUBTIME', 'TIMEDIFF',
  'TIMESTAMPDIFF', 'FROM_DAYS', 'TO_DAYS', 'LAST_DAY', 'MAKEDATE', 'MAKETIME',
  'PERIOD_ADD', 'PERIOD_DIFF', 'QUARTER', 'TO_SECONDS', 'TIME_TO_SEC', 'UNIX_TIMESTAMP'
]

const sqlOperators = [
  '=', '<>', '!=', '<', '<=', '>', '>=', '<=>', 'IS', 'IS NOT', 'LIKE', 'NOT LIKE',
  'REGEXP', 'NOT REGEXP', 'RLIKE', 'NOT RLIKE', 'SOUNDS LIKE', 'IN', 'NOT IN',
  'BETWEEN', 'NOT BETWEEN', 'AND', 'OR', 'NOT', 'XOR', 'DIV', 'MOD', '&', '|',
  '^', '<<', '>>', '~', '!', '&&', '||', ':=', '=', '+=', '-=', '*=', '/=', '%=',
  '&=', '|=', '^=', '<<=', '>>=', '->', '->>'
]

self.MonacoEnvironment = {
  getWorker(workerId, label) {
    return new editorWorker();
  },
};


// 初始化编辑器
const initEditor = () => {
  if (!container.value || editor) return

  // 清理之前的自动完成提供程序
  if (completionProvider) {
    completionProvider.dispose()
    completionProvider = null
  }

  // 配置SQL语言特性
  monaco.languages.register({ id: 'sql' })
  monaco.languages.setMonarchTokensProvider('sql', {
    keywords: sqlKeywords,
    operators: sqlOperators,
    builtinFunctions: sqlFunctions,
    tokenizer: {
      root: [
        [/[a-zA-Z_]\w*/, { cases: {
          '@keywords': 'keyword',
          '@builtinFunctions': 'predefined',
          '@default': 'identifier'
        }}],
        [/[<>!~?:&|+\-*/^%]+/, 'operator'],
        [/[{}()\[\]]/, '@brackets'],
        [/'([^'\\]|\\.)*$/, 'string.invalid'],
        [/'/, { token: 'string.quote', bracket: '@open', next: '@string' }],
        [/"([^"\\]|\\.)*$/, 'string.invalid'],
        [/"/, { token: 'string.quote', bracket: '@open', next: '@string_double' }],
        [/`/, { token: 'identifier.quote', bracket: '@open', next: '@identifier' }],
        [/[0-9]*\.[0-9]+([eE][-+]?[0-9]+)?/, 'number.float'],
        [/[0-9]+/, 'number'],
        [/--+.*$/, 'comment'],
        [/\/\*/, { token: 'comment.quote', bracket: '@open', next: '@comment' }],
      ],
      string: [
        [/[^']+/, 'string'],
        [/'/, { token: 'string.quote', bracket: '@close', next: '@pop' }]
      ],
      string_double: [
        [/[^"]+/, 'string'],
        [/"/, { token: 'string.quote', bracket: '@close', next: '@pop' }]
      ],
      identifier: [
        [/[^`]+/, 'identifier'],
        [/`/, { token: 'identifier.quote', bracket: '@close', next: '@pop' }]
      ],
      comment: [
        [/[^/*]+/, 'comment'],
        [/\*\//, { token: 'comment.quote', bracket: '@close', next: '@pop' }],
        [/./, 'comment']
      ]
    }
  })

  // 注册SQL自动完成提供程序
  completionProvider = monaco.languages.registerCompletionItemProvider('sql', {
    triggerCharacters: [' ', '.', '(', ',', ';'],
    provideCompletionItems: (model, position) => {
      const suggestions: monaco.languages.CompletionItem[] = []

      // 获取当前行的内容
      const lineContent = model.getLineContent(position.lineNumber)
      const wordUntilPosition = model.getWordUntilPosition(position)
      const wordRange = new monaco.Range(
        position.lineNumber,
        wordUntilPosition.startColumn,
        position.lineNumber,
        wordUntilPosition.endColumn
      )

      // 检查当前正在输入的字符是否为数字或英文字母
      const currentWord = wordUntilPosition.word
      const isAlphanumeric = /^[a-zA-Z0-9]*$/.test(currentWord)
      
      // 如果当前单词包含非数字或英文字母的字符，不显示自动提示
      if (!isAlphanumeric) {
        return { suggestions: [] }
      }

      // 分析当前上下文
      const context = analyzeContext(lineContent, position.column)
      
      // 调试信息
      console.log('SQL Editor Context:', context)
      console.log('Databases for editor:', props.databases)
      console.log('Line content:', lineContent)
      console.log('Column position:', position.column)

      // 添加自定义提示（最高优先级）
      for (const v of props.pointOut) {
        suggestions.push({
          label: v.caption,
          kind: monaco.languages.CompletionItemKind.Keyword,
          insertText: v.value,
          sortText: `0_${v.score}_${v.caption}`,
          range: wordRange
        })
      }

      // 始终提供数据库和表名建议，不管上下文如何
      console.log('SQL Editor - props.databases:', props.databases)
      console.log('SQL Editor - props.databases length:', props.databases?.length)
      
      if (props.databases && props.databases.length > 0) {
        console.log('Adding database suggestions...')
        console.log('Available databases:', props.databases)
        
        // 添加数据库名称（按字母顺序）
        props.databases
          .sort((a, b) => a.name.localeCompare(b.name))
          .forEach(db => {
          suggestions.push({
            label: db.name,
            kind: monaco.languages.CompletionItemKind.Class,
            insertText: db.name,
            detail: '数据库',
            sortText: `1_${db.name}`,
              range: wordRange,
              insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet
          })
        })

        // 添加表名称（按字母顺序）
        props.databases.forEach(db => {
          if (db.tables && db.tables.length > 0) {
            console.log(`Adding table suggestions for database ${db.name}:`, db.tables)
            db.tables
              .sort((a, b) => a.name.localeCompare(b.name))
              .forEach(table => {
              suggestions.push({
                label: table.name,
                kind: monaco.languages.CompletionItemKind.Class,
                insertText: table.name,
                detail: `表 (${db.name})`,
                sortText: `2_${table.name}`,
                  range: wordRange,
                  insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet
                })
                
                // 如果有字段信息，也添加字段建议（按字母顺序）
                if (table.columns && table.columns.length > 0) {
                  table.columns
                    .sort((a, b) => a.name.localeCompare(b.name))
                    .forEach(column => {
                      suggestions.push({
                        label: `${table.name}.${column.name}`,
                        kind: monaco.languages.CompletionItemKind.Field,
                        insertText: `${table.name}.${column.name}`,
                        detail: `${column.dataType} (${db.name}.${table.name})`,
                        sortText: `3_${table.name}.${column.name}`,
                        range: wordRange,
                        insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet
                      })
                    })
                }
            })
          }
        })
      }

      sqlLanguage.keywords.forEach((item: string) => {
        suggestions.push({
          label: item,
          kind: monaco.languages.CompletionItemKind.Keyword,
          insertText: item,
          sortText: `4_${item}`,
          range: wordRange
        });
      })
      sqlLanguage.operators.forEach((item: string) => {
        suggestions.push({
          label: item,
          kind: monaco.languages.CompletionItemKind.Operator,
          insertText: item,
          sortText: `5_${item}`,
          range: wordRange
        });
      })
      sqlLanguage.builtinFunctions.forEach((item: string) => {
        suggestions.push({
          label: item,
          kind: monaco.languages.CompletionItemKind.Function,
          insertText: item,
          sortText: `6_${item}`,
          range: wordRange
        });
      })
      sqlLanguage.builtinVariables.forEach((item: string) => {
        suggestions.push({
          label: item,
          kind: monaco.languages.CompletionItemKind.Variable,
          insertText: item,
          sortText: `7_${item}`,
          range: wordRange
        });
      })

      // 去重处理：根据label去重，保留第一个出现的项
      const uniqueSuggestions = suggestions.filter((suggestion, index, self) => 
        index === self.findIndex(s => s.label === suggestion.label)
      );

      // 根据sortText进行排序，确保优先级正确
      uniqueSuggestions.sort((a, b) => {
        const sortA = a.sortText || `9_${a.label}`;
        const sortB = b.sortText || `9_${b.label}`;
        return sortA.localeCompare(sortB);
      });

      console.log('Sorted suggestions:', uniqueSuggestions.map(s => ({ label: s.label, sortText: s.sortText })));

      return { suggestions: uniqueSuggestions }
    }
  })

  // 为vs主题定义自定义光标颜色
  if (getTheme.value === 'vs') {
    monaco.editor.defineTheme('vs-custom', {
      base: 'vs',
      inherit: true,
      rules: [],
      colors: {
        'editorCursor.foreground': '#000000', // 黑色光标
        'editorCursor.background': '#ffffff'  // 白色背景
      }
    })
  }

  // 创建编辑器实例
  editor = monaco.editor.create(container.value, {
    value: props.value,
    language: 'sql',
    theme: getTheme.value === 'vs' ? 'vs-custom' : getTheme.value,
    automaticLayout: true,
    minimap: { enabled: false },
    fontSize: Number(props.fontSize),
    tabSize: 2,
    readOnly: props.read,
    scrollBeyondLastLine: false,
    roundedSelection: false,
    cursorStyle: 'line',
    glyphMargin: true,
    useTabStops: false,
    autoIndent: 'advanced',
    formatOnPaste: true,
    formatOnType: true,
    // 启用语法检测和自动完成
    quickSuggestions: {
      other: true,
      comments: false,
      strings: false
    },
    // 启用自动完成
    wordBasedSuggestions: 'allDocuments',
    // 启用自动完成
    suggestOnTriggerCharacters: true,
    acceptSuggestionOnCommitCharacter: true,
    acceptSuggestionOnEnter: 'on',
    // 配置建议行为
    suggest: {
      showKeywords: true,
      showSnippets: true,
      showClasses: true,
      showFunctions: true,
      showVariables: true,
      showConstants: true,
      showEnums: true,
      showEnumMembers: true,
      showColors: true,
      showFiles: true,
      showReferences: true,
      showFolders: true,
      showTypeParameters: true,
      showWords: true,
      showUsers: true,
      showIssues: true,
      showOperators: true,
      showUnits: true,
      showValues: true
    },
    // 启用语法错误提示
    // diagnostics: {
    //   noSemanticValidation: false,
    //   noSyntaxValidation: false
    // }
  })

  // 监听内容变化
  editor.onDidChangeModelContent(() => {
    if (editor) {
      const value = editor.getValue()
      codesCopy.value = value
      if (value !== props.value) {
      emit('update:value', value)
      }
    }
  })

  // 使用ResizeObserver监听容器大小变化
  const resizeObserver = new ResizeObserver(() => {
    editor?.layout()
  })
  resizeObserver.observe(container.value)

  // 组件卸载时清理ResizeObserver
  onBeforeUnmount(() => {
    resizeObserver.disconnect()
  })
}

// 格式化SQL
const formatSql = () => {
  if (!editor) return

  try {
    const value = editor.getValue()
    editor.setValue(format(value))
    ElMessage.success('SQL格式化成功')
  } catch (e) {
    ElMessage.error('SQL格式化失败：' + (e as Error).message)
    console.error(e)
  }
}

// 复制内容
const copy = () => {
  if (!editor) return

  const value = editor.getValue()
  navigator.clipboard.writeText(value)
    .then(() => ElMessage.success('复制成功'))
    .catch(() => ElMessage.error('复制失败'))
}

// 在当前光标位置插入文本
const insertText = (text: string) => {
  if (!editor) return

  const selection = editor.getSelection()
  if (selection) {
    const position = selection.getPosition()
    const range = new monaco.Range(
      position.lineNumber,
      position.column,
      position.lineNumber,
      position.column
    )

    // 获取当前行的内容
    const lineContent = editor.getModel()?.getLineContent(position.lineNumber) || ''

    // 如果当前行不是空行且不以空格结尾，添加一个空格
    const textToInsert = lineContent && !lineContent.endsWith(' ') ? ` ${text}` : text

    editor.executeEdits('', [{
      range: range,
      text: textToInsert,
      forceMoveMarkers: true
    }])

    // 更新光标位置
    editor.setPosition({
      lineNumber: position.lineNumber,
      column: position.column + textToInsert.length
    })

    // 聚焦编辑器
    editor.focus()
  }
}

// 设置编辑器内容
const setText = (text: string) => {
  if (!editor) return

  const currentPosition = editor.getPosition()
  editor.setValue(text)

  if (currentPosition) {
    editor.setPosition(currentPosition)
    editor.focus()
  }
}

// 设置主题
const setTheme = (isDark: boolean) => {
  const theme = isDark ? 'vs-dark' : 'vs'
  if (theme === 'vs') {
    // 为vs主题定义自定义光标颜色
    monaco.editor.defineTheme('vs-custom', {
      base: 'vs',
      inherit: true,
      rules: [],
      colors: {
        'editorCursor.foreground': '#000000', // 黑色光标
        'editorCursor.background': '#ffffff'  // 白色背景
      }
    })
    monaco.editor.setTheme('vs-custom')
  } else {
    monaco.editor.setTheme(theme)
  }
}

// 监听数据库结构变化，重新注册自动完成提供程序
  watch(() => props.databases, (newDatabases) => {
    console.log('SQL Editor - databases changed:', newDatabases)
  if (editor) {
    // 重新初始化编辑器以更新自动完成
    initEditor()
  }
}, { deep: true })

// 监听props.value变化，外部v-model变更时同步到编辑器
watch(() => props.value, (newVal) => {
  if (editor && newVal !== editor.getValue()) {
    editor.setValue(newVal || '')
  }
})

// 组件挂载时初始化编辑器
onMounted(() => {
  initEditor()
  sdk.getEventBus().on("changeEvSettings",(settings: any)=>{
    const newTheme = settings.theme == 'dark' ? "vs-dark" : "vs"
    if (newTheme === 'vs') {
      // 为vs主题定义自定义光标颜色
      monaco.editor.defineTheme('vs-custom', {
        base: 'vs',
        inherit: true,
        rules: [],
        colors: {
          'editorCursor.foreground': '#000000', // 黑色光标
          'editorCursor.background': '#ffffff'  // 白色背景
        }
      })
      monaco.editor.setTheme('vs-custom')
    } else {
      monaco.editor.setTheme(newTheme)
    }
  })
  // 向父组件传递编辑器实例
  emit('mounted', {
    insertText,
    setText,
    setTheme
  })
})

// 组件卸载时销毁编辑器
onBeforeUnmount(() => {
  if (completionProvider) {
    completionProvider.dispose()
    completionProvider = null
  }
  if (editor) {
    editor.dispose()
    editor = null
  }
})

// 获取编辑器内容
const getValue = () => {
  return editor ? editor.getValue() : ''
}

// 获取选中的内容
const getSelectedText = () => {
  if (!editor) return ''
  const selection = editor.getSelection()
  if (!selection) return ''
  return editor.getModel()?.getValueInRange(selection) || ''
}

// 设置编辑器内容
const setValue = (text: string) => {
  if (!editor) return
  editor.setValue(text)
}

// 设置编辑器内容并选中指定范围
const setValueAndSelect = (text: string, startLine: number, startColumn: number, endLine: number, endColumn: number) => {
  if (!editor) return
  editor.setValue(text)

  // 设置选中范围
  editor.setSelection({
    startLineNumber: startLine,
    startColumn: startColumn,
    endLineNumber: endLine,
    endColumn: endColumn
  })

  // 聚焦编辑器
  editor.focus()
}

// 聚焦编辑器
const focus = () => {
  if (!editor) return
  editor.focus()
}

// 暴露方法给父组件
defineExpose({
  setText,
  setTheme,
  insertText,
  getValue,
  setValue,
  setValueAndSelect,
  focus,
  getSelectedText
})
</script>

<style scoped>
.tools-box {
  display: flex;
  line-height: 1;
  font-size: 12px;
  padding: 8px 15px;
  align-items: center;
  justify-content: space-between;
  border-top: 1px solid var(--el-border-color);
}

.tools-list {
  display: flex;
}

.aides {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  transition: color 0.3s;
}

.aides:hover {
  color: var(--el-color-primary);
}
</style>
