#!/bin/bash

echo "========================================"
echo "多渠道消息转发系统 - Vue3前端 (pnpm)"
echo "========================================"
echo

echo "检查Node.js环境..."
if ! command -v node &> /dev/null; then
    echo "错误: 未找到Node.js，请先安装Node.js"
    echo "下载地址: https://nodejs.org/"
    exit 1
fi

echo "Node.js版本:"
node --version

echo
echo "检查pnpm环境..."
if ! command -v pnpm &> /dev/null; then
    echo "警告: 未找到pnpm，正在安装..."
    if command -v npm &> /dev/null; then
        npm install -g pnpm
    else
        echo "正在使用官方脚本安装pnpm..."
        curl -fsSL https://get.pnpm.io/install.sh | sh -
        source ~/.bashrc
    fi

    if ! command -v pnpm &> /dev/null; then
        echo "错误: pnpm安装失败"
        echo "请手动安装: npm install -g pnpm"
        exit 1
    fi
fi

echo "pnpm版本:"
pnpm --version

echo
echo "检查项目文件完整性..."
node check-files.js

if [ $? -ne 0 ]; then
    echo "错误: 项目文件不完整"
    exit 1
fi

echo
echo "安装依赖包..."
pnpm install

if [ $? -ne 0 ]; then
    echo "错误: 依赖包安装失败"
    exit 1
fi

echo
echo "启动开发服务器..."
echo "访问地址: http://localhost:3000"
echo "按 Ctrl+C 停止服务器"
echo

pnpm dev
