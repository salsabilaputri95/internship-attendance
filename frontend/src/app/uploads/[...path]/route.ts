import { NextRequest, NextResponse } from "next/server";

const getBackendUrl = (): string => {
  return (
    process.env.BACKEND_URL ||
    process.env.INTERNAL_BACKEND_URL ||
    "http://127.0.0.1:8080"
  ).replace(/\/api\/?$/, "");
};

const SAFE_FILENAME_REGEX = /^[a-zA-Z0-9._-]+$/;

export async function GET(
  request: NextRequest,
  { params }: { params: Promise<{ path: string[] }> }
) {
  const { path } = await params;
  const segments = path || [];
  if (segments.length !== 1 || !SAFE_FILENAME_REGEX.test(segments[0]) || segments[0].includes("..")) {
    return new NextResponse("Invalid file path", { status: 400 });
  }

  const targetUrl = `${getBackendUrl()}/uploads/${segments[0]}`;
  const forwardHeaders = new Headers();
  const cookie = request.headers.get("cookie");
  if (cookie) {
    forwardHeaders.set("cookie", cookie);
  }
  const authorization = request.headers.get("authorization");
  if (authorization) {
    forwardHeaders.set("authorization", authorization);
  }

  try {
    const response = await fetch(targetUrl, {
      headers: forwardHeaders,
      cache: "no-store",
    });
    if (response.status === 401 || response.status === 403) {
      return new NextResponse("Unauthorized", { status: response.status });
    }
    if (!response.ok) {
      return new NextResponse("File not found", { status: 404 });
    }
    const data = await response.arrayBuffer();
    return new NextResponse(data, {
      status: 200,
      headers: {
        "Content-Type": response.headers.get("Content-Type") || "image/jpeg",
        "X-Content-Type-Options": "nosniff",
        "Cache-Control": "private, max-age=3600",
      },
    });
  } catch {
    return new NextResponse("Failed to load image", { status: 500 });
  }
}
