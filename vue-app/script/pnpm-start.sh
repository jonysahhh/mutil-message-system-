#!/bin/bash

echo "========================================"
echo "多渠道消息转发系统 - Vue3前端 (pnpm快速启动)"
echo "========================================"
echo

# 检查是否已安装pnpm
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
echo "快速安装依赖并启动..."
pnpm install && pnpm dev
