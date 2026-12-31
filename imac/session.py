"""One persistent local Codex app-server thread for the personal coach."""
import asyncio
import json
import os
from pathlib import Path
import re
import subprocess
import tomllib
import uuid

PROJECT = Path(__file__).resolve().parents[1]
TITLE = "롤 피드백 · LiveCoach"


def command():
    args = ["codex", "app-server", "--stdio"]
    for feature in ("shell_tool", "multi_agent", "apps", "plugins", "hooks",
                    "computer_use", "image_generation", "view_image", "in_app_browser"):
        args += ["--disable", feature]
    args += ["-c", 'web_search="disabled"', "-c", "notify=[]"]
    cfg = Path(os.environ.get("CODEX_HOME", Path.home()/".codex"))/"config.toml"
    if cfg.exists():
        with cfg.open("rb") as f:
            for key in tomllib.load(f).get("mcp_servers", {}):
                if not re.fullmatch(r"[a-zA-Z0-9_-]+", key):
                    raise ValueError("Unsupported MCP name")
                args += ["-c", f"mcp_servers.{key}.enabled=false"]
    return args


class Client:
    def __init__(self, process):
        self.process = process
        self.seq = 0

    async def send(self, **message):
        self.process.stdin.write(json.dumps(message, ensure_ascii=False).encode()+b"\n")
        await self.process.stdin.drain()

    async def receive(self):
        line = await self.process.stdout.readline()
        if not line:
            raise RuntimeError("Codex 연결 종료")
        return json.loads(line)

    async def deny(self, msg):
        await self.send(id=msg["id"], error={"code": -32601, "message": "Unsupported request"})

    async def call(self, method, **params):
        self.seq += 1
        await self.send(id=self.seq, method=method, params=params)
        while True:
            msg = await self.receive()
            if "method" in msg:
                if "id" in msg:
                    await self.deny(msg)
                continue
            if msg.get("id") == self.seq:
                if "error" in msg:
                    raise RuntimeError(f"{method} {msg['error']['code']}")
                return msg["result"]

    async def attach(self, root, tools, instructions, practice):
        await self.call("initialize", clientInfo={"name": "livecoach", "title": "LiveCoach", "version": "1.0"},
                        capabilities={"experimentalApi": True})
        await self.send(method="initialized")
        config = (await self.call("config/read", cwd=str(PROJECT)))["config"]
        if any(v.get("enabled", True) for v in config.get("mcp_servers", {}).values()):
            raise RuntimeError("외부 MCP 연결 차단 실패")
        key = root/".coach-thread"
        options = dict(cwd=str(PROJECT), sandbox="read-only", approvalPolicy="never",
                       developerInstructions=instructions)
        if key.exists() and not practice:
            saved = str(uuid.UUID(key.read_text().strip()))
            result = await self.call("thread/resume", threadId=saved, excludeTurns=True, **options)
            if result["thread"]["id"] != saved:
                raise RuntimeError("전담 세션 ID 불일치")
            return saved
        result = await self.call("thread/start", dynamicTools=tools, ephemeral=practice, **options)
        thread = str(uuid.UUID(result["thread"]["id"]))
        if not practice:
            with key.open("x") as stream:
                os.fchmod(stream.fileno(), 0o600)
                stream.write(thread)
        return thread

    async def turn(self, thread, prompt, handler):
        result = await self.call("turn/start", threadId=thread,
                                 input=[{"type": "text", "text": prompt, "text_elements": []}])
        turn = result["turn"]["id"]
        final = ""
        while True:
            msg = await self.receive()
            method, params = msg.get("method"), msg.get("params") or {}
            if "id" in msg and method:
                if (method != "item/tool/call" or params.get("threadId") != thread
                        or params.get("turnId") != turn):
                    await self.deny(msg)
                    continue
                try:
                    items = await asyncio.to_thread(handler, params["tool"], params["arguments"])
                    reply = dict(success=True, contentItems=items)
                except (KeyError, ValueError, TypeError, OSError, subprocess.SubprocessError) as exc:
                    reason = str(exc)[:220] if isinstance(exc, ValueError) else "입력이나 영상 구간을 확인하세요."
                    reply = dict(success=False, contentItems=[{"type": "inputText", "text": reason}])
                await self.send(id=msg["id"], result=reply)
            elif params.get("threadId") == thread:
                if method == "item/completed" and params.get("turnId") == turn:
                    item = params["item"]
                    if item["type"] == "agentMessage" and item.get("phase") != "commentary":
                        final = item["text"].strip()
                if method == "turn/completed" and params["turn"]["id"] == turn:
                    if params["turn"]["status"] != "completed" or not final:
                        raise RuntimeError("Codex 코칭 미완료")
                    return final


async def _request(root, tools, instructions, prompt, handler, practice):
    env = {k: os.environ[k] for k in ("PATH", "HOME", "USER", "LANG", "TMPDIR", "CODEX_HOME") if k in os.environ}
    process = await asyncio.create_subprocess_exec(*command(), cwd=PROJECT, env=env,
            stdin=asyncio.subprocess.PIPE, stdout=asyncio.subprocess.PIPE,
            stderr=asyncio.subprocess.DEVNULL, limit=64*1024*1024)
    try:
        client = Client(process)
        thread = await client.attach(root, tools, instructions, practice)
        text = await client.turn(thread, prompt, handler)
        if hasattr(handler, "report") and handler.report is None:
            text = await client.turn(thread, "아직 이 경기의 save_review가 성공하지 않았어. 미확인 원본과 오류를 "
                                     "점검하고 제출한 뒤 코칭 전문을 다시 작성해 줘.", handler)
        if not practice:
            try:
                await client.call("thread/name/set", threadId=thread, name=TITLE)
            except RuntimeError:
                print("세션 이름 저장 실패", flush=True)
        return text
    finally:
        process.stdin.close()
        try:
            await asyncio.wait_for(process.wait(), timeout=5)
        except asyncio.TimeoutError:
            process.kill()
            await process.wait()


def request(root, tools, instructions, prompt, handler, practice=False):
    return asyncio.run(asyncio.wait_for(_request(root, tools, instructions, prompt, handler, practice), 1800))
