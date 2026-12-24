# 常见问题排查

## wails3 dev / build 卡住不动（npm install 完成后无响应）

### 症状

运行 `wails3 dev` 或 `wails3 build`，前端依赖安装完成后终端长时间没有任何输出，像是卡死，等几分钟可能才继续（或一直不动）。

### 根因

wails3 的构建流程由 [build/Taskfile.yml](../build/Taskfile.yml) 驱动（go-task）。其中 `generate:bindings` 任务声明了 `sources: **/*.[jt]s`，go-task 每次执行前会对 sources 匹配到的所有文件计算校验和，以判断是否需要重新生成 bindings。

如果**项目根目录**存在 `node_modules`（比如误在根目录执行了 `npm install ant-design-vue`，会产生上万个 js/ts 文件），这个通配符会静默遍历全部文件，耗时数分钟且无任何输出——表现为“卡住”。

### 修复（本模板已应用）

在 `build/Taskfile.yml` 的 `generate:bindings` 任务 sources 中排除 node_modules：

```yaml
generate:bindings:
  sources:
    - "**/*.[jt]s"
      - exclude: frontend/**/*
      - exclude: node_modules/**/*   # ← 关键：排除根目录 node_modules
```

> 注意：`wails3 init` 生成的新项目默认没有这条 exclude，新建项目后如果遇到同样问题，按此修改即可。

### 如何确认是不是这个问题

1. 卡住时打开任务管理器，`wails3` 进程存在但**没有任何子进程**（正常构建会有 go/npm 子进程）
2. 手动分步执行验证：`wails3 generate bindings`（正常约 20 秒内完成）、`cd frontend && npm run build:dev`（正常约 10 秒内完成）都能独立跑通

如果符合以上特征，就是校验和扫描问题，按上述修复。

## 前端依赖应该装在哪？

**一律装在 `frontend/` 目录下**，不要在项目根目录执行 `npm install`：

```bash
cd frontend
npm install <包名>
```

原因：

1. wails3 自带前端依赖管理：`build/Taskfile.yml` 中的 `install:frontend:deps` 任务会在 `frontend/` 目录执行 `npm install`，并基于 `package.json` / `package-lock.json` 的校验和决定是否需要重装。只要依赖写在 `frontend/package.json` 里，`wails3 dev` 会自动安装，无需手动干预
2. 根目录出现 `node_modules` 会触发上面的卡住问题
3. wails3 支持多种包管理器（npm/pnpm/yarn/bun），通过 `PACKAGE_MANAGER` 变量切换，对应的任务都指向 `frontend/` 目录

### 正确安装方式（必读）

```bash
# 1. 确认当前目录是 frontend（重要！）
cd frontend

# 2. 安装依赖，会自动写入 frontend/package.json
npm install <包名>
```

安装后检查两点：

- 包名应出现在 `frontend/package.json` 的 `dependencies` 中
- 项目根目录**不应该**出现 package.json / node_modules

### 为什么会误装到根目录？

npm 安装包时，从当前目录**向上**查找最近的 package.json，把依赖写入那里；如果向上都找不到，就在当前目录新建一个 package.json。

所以误装的典型场景是：**终端的工作目录停在项目根目录**（比如 IDE 打开项目时默认的终端就在根目录），此时执行 `npm install <包名>`：

1. 向上找不到任何 package.json（frontend/ 在下级目录，向上查找找不到它）
2. npm 于是在根目录新建 package.json 并安装
3. 根目录出现上万个文件的 node_modules，触发上面的卡住问题

一个典型特征：根目录 package.json 连 `name` 字段都没有，只有 dependencies——这就是 npm 自动生成的痕迹。所以安装前先 `pwd`（PowerShell）确认目录，或直接使用 `cd frontend; npm install <包名>` 一行命令。

### 本项目现状

本模板早期曾误将 `ant-design-vue`、`vue-router` 装到根目录，**现已迁移到 frontend/package.json**（并显式声明了代码中直接使用的 `@ant-design/icons-vue`），根目录的 package.json / package-lock.json / node_modules 已清理。当前结构是标准形态，可作参考。
