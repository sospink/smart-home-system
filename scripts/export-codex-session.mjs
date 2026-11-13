#!/usr/bin/env node

import { createReadStream, writeFileSync } from "node:fs";
import { createInterface } from "node:readline";

const [sourcePath, targetPath, expectedSessionID] = process.argv.slice(2);

if (!sourcePath || !targetPath || !expectedSessionID) {
  console.error("用法: node scripts/export-codex-session.mjs <源 JSONL> <目标 Markdown> <会话 ID>");
  process.exit(1);
}

const messages = [];
let sessionMeta;

function redactSensitiveText(text) {
  return text
    .replace(/(Bearer\s+)[A-Za-z0-9._~+\/-]{16,}/gi, "$1[已脱敏]")
    .replace(/((?:HA[_ -]?TOKEN|access[_ -]?token|长期访问令牌|API[_ -]?KEY|secret)\s*[:=：]\s*)\S+/gi, "$1[已脱敏]")
    .replace(/((?:临时)?密码(?:是|为)?\s*[:=：]?\s*)[^\s，。；`]+/g, "$1[已脱敏]")
    .replace(/((?:HA\s*)?登录\s*[:：]\s*[^/\n]+\/\s*)[^\s`]+/gi, "$1[已脱敏]")
    .replace(/(eyJ[A-Za-z0-9_-]{20,}\.[A-Za-z0-9_-]{20,}\.[A-Za-z0-9_-]{10,})/g, "[JWT 已脱敏]");
}

function cleanMessage(text) {
  return redactSensitiveText(text)
    .replace(/\s*<in-app-browser-context[\s\S]*?<\/in-app-browser-context>\s*/g, "\n")
    .replace(/^\s*## My request for Codex:\s*/m, "")
    .trim();
}

const lines = createInterface({
  input: createReadStream(sourcePath, { encoding: "utf8" }),
  crlfDelay: Infinity,
});

for await (const line of lines) {
  if (!line.trim()) continue;

  let record;
  try {
    record = JSON.parse(line);
  } catch {
    continue;
  }

  if (record.type === "session_meta") {
    sessionMeta = record.payload;
    continue;
  }

  if (record.type !== "event_msg") continue;
  if (!["user_message", "agent_message"].includes(record.payload?.type)) continue;

  const content = cleanMessage(record.payload.message ?? "");
  if (!content) continue;

  const role = record.payload.type === "user_message" ? "用户" : "Codex";
  const previous = messages.at(-1);
  if (previous?.role === role && previous?.content === content) continue;

  messages.push({
    timestamp: record.timestamp ?? "",
    role,
    content,
  });
}

const actualSessionID = sessionMeta?.session_id ?? sessionMeta?.id;
if (actualSessionID !== expectedSessionID) {
  console.error(`会话 ID 不匹配: 实际 ${actualSessionID ?? "未知"}, 期望 ${expectedSessionID}`);
  process.exit(1);
}

const markdown = [
  `# Codex 会话上下文：${expectedSessionID}`,
  "",
  "> 本文件由原始 Codex JSONL 会话机械转换生成，仅保留用户消息和 Codex 对用户可见的回复/进度。内部推理、工具调用、系统提示和工具输出未导出；密码、Token、API Key 等敏感信息已脱敏。",
  "",
  `- 原始会话 ID：\`${expectedSessionID}\``,
  `- 原始工作目录：\`${sessionMeta?.cwd ?? "未知"}\``,
  `- 原始创建时间：\`${sessionMeta?.timestamp ?? "未知"}\``,
  `- 导出消息数：\`${messages.length}\``,
  `- 导出时间：\`${new Date().toISOString()}\``,
  "",
  "## 对话记录",
  "",
  ...messages.flatMap((message, index) => [
    `### ${index + 1}. ${message.role} · ${message.timestamp}`,
    "",
    message.content,
    "",
  ]),
].join("\n");

writeFileSync(targetPath, markdown, "utf8");
console.log(`已导出 ${messages.length} 条消息到 ${targetPath}`);
