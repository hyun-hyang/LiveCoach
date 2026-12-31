"""Real MCP over stdio, real Apps Script code with synthetic accounts/Drive."""
import asyncio
import base64
import json
import subprocess
import sys
from pathlib import Path

from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client

here = Path(__file__).resolve()


def serve():
    import server
    import json as codec
    import httpx

    node = subprocess.Popen(["node", here.parents[1]/"drive/test.cjs", sys.argv[2]],
                            stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
    assert node.stdout.readline().startswith("PASS")

    def send(obj):
        node.stdin.write(codec.dumps(obj)+"\n")
        node.stdin.flush()
        return node.stdout.readline().strip()

    def mock_post(url, json, **_):
        value = send(json)
        if json["action"] == "pairReview":
            assert send({"mockApprove": value}) == "ok"
        return httpx.Response(200, text=value)

    server.httpx.post = mock_post
    try:
        server.app.run()
    finally:
        node.stdin.close()
        node.wait(timeout=5)


async def test():
    settings = StdioServerParameters(command=sys.executable, args=[str(here),"mock",sys.argv[1]],
        env={"LIVECOACH_STORAGE":"https://script.google.com/macros/s/mock/exec",
             "LIVECOACH_PHONE":"https://script.google.com/macros/s/mockphone/exec"})
    async with stdio_client(settings) as (r,w), ClientSession(r,w) as client:
        await client.initialize()
        print([x.name for x in (await client.list_tools()).tools])
        assert (await client.call_tool("latest_match", {})).isError
        assert not (await client.call_tool("connect_livecoach", {})).isError
        response=await client.call_tool("latest_match", {})
        meta=json.loads(response.content[0].text)
        print(meta)
        assert meta["report"]=="LiveCoach | b"
        assert (await client.call_tool("match_frames", {"filename":"other.mp4","seconds":[1]})).isError
        result=await client.call_tool("match_frames", {"filename":meta["videos"][0]["name"],
                                                     "seconds":[1,299,301,599]})
        print([x.text for x in result.content if x.type=="text"])
        frames=[base64.b64decode(x.data) for x in result.content if x.type=="image"]
        assert len(frames)==4
        for i,frame in enumerate(frames):
            assert frame.startswith(b'\xff\xd8')
            if len(sys.argv)>2:
                (Path(sys.argv[2])/f"test-{i}.jpg").write_bytes(frame)


if __name__=="__main__":
    if sys.argv[1]=="mock":
        serve()
    else:
        asyncio.run(test())
