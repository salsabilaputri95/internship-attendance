import { NextRequest, NextResponse } from "next/server";

const getBackendUrl = (): string => {
  return (
    process.env.BACKEND_URL ||
    process.env.INTERNAL_BACKEND_URL ||
    "http://127.0.0.1:8080"
  ).replace(/\/api\/?$/, "");
};

const HOP_BY_HOP_HEADERS = new Set([
  "transfer-encoding",
  "connection",
  "keep-alive",
  "content-encoding",
]);

async function handleProxy(
  request: NextRequest,
  { params }: { params: Promise<{ path: string[] }> }
) {
  const { path } = await params;
  const segments = path || [];
  if (segments.some((seg) => seg === ".." || seg.includes("..") || seg.includes("\\"))) {
    return NextResponse.json(
      { success: false, message: "Path permintaan tidak valid" },
      { status: 400 }
    );
  }

  const pathStr = segments.join("/");
  const search = request.nextUrl.search || "";
  const backendBase = getBackendUrl();
  const targetUrl = `${backendBase}/api/${pathStr}${search}`;

  // Forward incoming headers (except host)
  const forwardHeaders = new Headers();
  request.headers.forEach((value, key) => {
    const lower = key.toLowerCase();
    if (lower !== "host" && lower !== "content-length") {
      forwardHeaders.set(key, value);
    }
  });

  try {
    const isBodyAllowed = !["GET", "HEAD"].includes(request.method);
    let bodyData: BodyInit | undefined = undefined;

    if (isBodyAllowed) {
      bodyData = await request.arrayBuffer();
    }

    const response = await fetch(targetUrl, {
      method: request.method,
      headers: forwardHeaders,
      body: bodyData,
      cache: "no-store",
    });

    const responseBody = await response.arrayBuffer();
    const responseHeaders = new Headers();
    response.headers.forEach((value, key) => {
      const lower = key.toLowerCase();
      if (!HOP_BY_HOP_HEADERS.has(lower) && lower !== "set-cookie") {
        responseHeaders.set(key, value);
      }
    });
    if (typeof response.headers.getSetCookie === "function") {
      for (const cookie of response.headers.getSetCookie()) {
        responseHeaders.append("set-cookie", cookie);
      }
    }

    return new NextResponse(responseBody, {
      status: response.status,
      statusText: response.statusText,
      headers: responseHeaders,
    });
  } catch (error: unknown) {
    console.error(`[API Proxy Error] -> ${targetUrl}:`, error);
    return NextResponse.json(
      {
        success: false,
        message: "Gagal menghubungi server backend. Silakan coba beberapa saat lagi.",
      },
      { status: 502 }
    );
  }
}

export const GET = handleProxy;
export const POST = handleProxy;
export const PUT = handleProxy;
export const DELETE = handleProxy;
export const PATCH = handleProxy;
export const OPTIONS = handleProxy;
