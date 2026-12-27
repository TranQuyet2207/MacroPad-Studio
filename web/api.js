const [secret, page] = location.hash.slice(1).split("/");
if (secret) sessionStorage.setItem("session", secret);
history.replaceState(null, "", location.pathname);
export const initial = page || "device";
export async function request(method, body = {}) {
  const response = await fetch("/" + method, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: "Bearer " + sessionStorage.getItem("session"),
    },
    body: JSON.stringify(body),
    signal: AbortSignal.timeout(3500),
  });
  if (!response.ok)
    throw Error(
      response.status === 403
        ? "Mở lại Studio từ biểu tượng khay hệ thống."
        : await response.text(),
    );
  return response.json();
}
