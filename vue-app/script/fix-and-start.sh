#!/bin/bash

echo "========================================"
echo "多渠道消息转发系统 - 一键修复并启动"
echo "========================================"
echo

echo "步骤1: 检查Node.js环境..."
if ! command -v node &> /dev/null; then
    echo "错误: 未找到Node.js，请先安装Node.js"
    echo "下载地址: https://nodejs.org/"
    exit 1
fi

echo "Node.js版本:"
node --version

echo
echo "步骤2: 检查并安装pnpm..."
if ! command -v pnpm &> /dev/null; then
    echo "正在安装pnpm..."
    if command -v npm &> /dev/null; then
        npm install -g pnpm
    else
        curl -fsSL https://get.pnpm.io/install.sh | sh -
        source ~/.bashrc
    fi
    
    if ! command -v pnpm &> /dev/null; then
        echo "错误: pnpm安装失败"
        exit 1
    fi
fi

echo "pnpm版本:"
pnpm --version

echo
echo "步骤3: 修复缺失文件..."
node fix-missing-files.js

echo
echo "步骤4: 检查文件完整性..."
node check-files.js
if [ $? -ne 0 ]; then
    echo "错误: 仍有文件缺失，请手动检查"
    exit 1
fi

echo
echo "步骤5: 安装依赖包..."
pnpm install
if [ $? -ne 0 ]; then
    echo "错误: 依赖包安装失败"
    exit 1
fi

echo
echo "步骤6: 启动开发服务器..."
echo "访问地址: http://localhost:3000"
echo "按 Ctrl+C 停止服务器"
echo

pnpm dev
