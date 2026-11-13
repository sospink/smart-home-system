from __future__ import annotations

from typing import Any

import requests


class SmartHomeApiError(RuntimeError):
    def __init__(self, message: str, status: int | None = None, payload: Any = None) -> None:
        super().__init__(message)
        self.status = status
        self.payload = payload


def _to_camel_case(key: str) -> str:
    parts = key.split("_")
    if len(parts) == 1:
        return key
    return parts[0] + "".join(part[:1].upper() + part[1:] for part in parts[1:])


def _clean_params(params: dict[str, Any]) -> dict[str, Any]:
    return {
        _to_camel_case(key): value
        for key, value in params.items()
        if value is not None and value != ""
    }


def _read_message(payload: Any, fallback: str) -> str:
    if isinstance(payload, dict):
        return str(payload.get("message") or payload.get("error") or fallback)
    return fallback


class _AuthResource:
    def __init__(self, client: "SmartHomeClient") -> None:
        self._client = client

    def login(self, username: str, password: str) -> Any:
        return self._client.request(
            "/auth/login",
            method="POST",
            auth=False,
            json={"username": username, "password": password},
        )

    def refresh(self, refresh_token: str) -> Any:
        return self._client.request(
            "/auth/refresh",
            method="POST",
            auth=False,
            json={"refresh_token": refresh_token},
        )


class _DeviceResource:
    def __init__(self, client: "SmartHomeClient") -> None:
        self._client = client

    def list(self, **params: Any) -> Any:
        return self._client.request("/devices", params=_clean_params(params))

    def get(self, device_id: int) -> Any:
        return self._client.request(f"/devices/{device_id}")

    def control(self, device_id: int, command: str) -> Any:
        return self._client.request(
            f"/devices/{device_id}/control",
            method="POST",
            json={"command": command},
        )


class _DataResource:
    def __init__(self, client: "SmartHomeClient") -> None:
        self._client = client

    def query(self, **params: Any) -> Any:
        return self._client.request("/data/query", params=_clean_params(params))

    def analytics(self, **params: Any) -> Any:
        return self._client.request("/data/analytics", params=_clean_params(params))


class _ReleaseResource:
    def __init__(self, client: "SmartHomeClient") -> None:
        self._client = client

    def list(self, **params: Any) -> Any:
        return self._client.request("/releases", params=_clean_params(params))


class _AuditResource:
    def __init__(self, client: "SmartHomeClient") -> None:
        self._client = client

    def logs(self) -> Any:
        return self._client.request("/audit/logs")


class _WorkspaceResource:
    def __init__(self, client: "SmartHomeClient") -> None:
        self._client = client

    def list(self, **params: Any) -> Any:
        return self._client.request("/tenants", params=_clean_params(params))

    def switch(self, workspace_id: int) -> Any:
        return self._client.request(f"/tenants/{workspace_id}/switch", method="POST")


class SmartHomeClient:
    def __init__(
        self,
        base_url: str = "http://localhost:8081/api/v1",
        access_token: str | None = None,
        timeout: float = 15,
    ) -> None:
        self.base_url = base_url.rstrip("/")
        self.access_token = access_token or ""
        self.timeout = timeout
        self.auth = _AuthResource(self)
        self.devices = _DeviceResource(self)
        self.data = _DataResource(self)
        self.releases = _ReleaseResource(self)
        self.audit = _AuditResource(self)
        self.workspaces = _WorkspaceResource(self)

    def set_access_token(self, access_token: str) -> None:
        self.access_token = access_token or ""

    def request(
        self,
        path: str,
        method: str = "GET",
        auth: bool = True,
        params: dict[str, Any] | None = None,
        json: Any = None,
        headers: dict[str, str] | None = None,
    ) -> Any:
        request_headers = {
            "Accept": "application/json",
            **(headers or {}),
        }
        if json is not None:
            request_headers["Content-Type"] = "application/json"
        if auth and self.access_token:
            request_headers["Authorization"] = f"Bearer {self.access_token}"
        response = requests.request(
            method,
            f"{self.base_url}{path}",
            params=params,
            json=json,
            headers=request_headers,
            timeout=self.timeout,
        )

        try:
            payload: Any = response.json()
        except ValueError:
            payload = response.text

        code = payload.get("code") if isinstance(payload, dict) else None
        if response.status_code >= 400 or (isinstance(code, int) and code >= 400):
            raise SmartHomeApiError(
                _read_message(payload, f"平台接口调用失败：{response.status_code}"),
                status=response.status_code,
                payload=payload,
            )

        if isinstance(payload, dict) and "data" in payload:
            return payload["data"]
        return payload
