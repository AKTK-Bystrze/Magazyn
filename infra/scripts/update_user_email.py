#!/usr/bin/env python3
"""Update a Magazyn user's email in both Supabase auth.users and public.profiles.

Agent Usage
-----------
Run remotely from local workspace over SSH (no file copy needed):
    ssh bill164 "python3 - <username> <new_email>" < infra/scripts/update_user_email.py
    ssh bill164 "python3 - <username> <new_email> --dry-run" < infra/scripts/update_user_email.py

Run directly on the server:
    python3 /opt/bystrze/Magazyn/infra/scripts/update_user_email.py <username> <new_email>

Options:
    --env-file PATH   Path to .env file containing PUBLIC_SUPABASE_URL and
                      SUPABASE_SERVICE_ROLE_KEY (defaults to ./.env or
                      /opt/bystrze/Magazyn/.env).
    --dry-run         Show matched user and planned changes without writing.

Behavior:
    - Looks up the user in public.profiles by username (case-insensitive exact match).
    - Aborts if 0 or more than 1 matching profiles are found.
    - Updates auth.users (email + email_confirm=true) and public.profiles (email).
    - Verifies both records match <new_email> before exiting 0.
"""

import argparse
import http.client
import json
import os
import sys
import urllib.parse
from typing import Any, Dict, List, Optional, Tuple


DEFAULT_ENV_PATHS = (".env", "/opt/bystrze/Magazyn/.env")


def parse_env_file(path: str) -> Dict[str, str]:
    """Read KEY=VALUE pairs from a .env file."""
    values: Dict[str, str] = {}
    with open(path, "r", encoding="utf-8") as handle:
        for raw_line in handle:
            line = raw_line.strip()
            if not line or line.startswith("#") or "=" not in line:
                continue
            key, val = line.split("=", 1)
            values[key.strip()] = val.strip().strip("\"'")
    return values


def load_supabase_config(env_file: Optional[str]) -> Tuple[str, str]:
    """Resolve PUBLIC_SUPABASE_URL and SUPABASE_SERVICE_ROLE_KEY."""
    env: Dict[str, str] = {}

    if env_file:
        if not os.path.isfile(env_file):
            raise FileNotFoundError(f"Env file not found: {env_file}")
        env.update(parse_env_file(env_file))
    else:
        for candidate in DEFAULT_ENV_PATHS:
            if os.path.isfile(candidate):
                env.update(parse_env_file(candidate))
                break

    url = os.environ.get("PUBLIC_SUPABASE_URL") or env.get("PUBLIC_SUPABASE_URL", "")
    key = os.environ.get("SUPABASE_SERVICE_ROLE_KEY") or env.get("SUPABASE_SERVICE_ROLE_KEY", "")
    if not url or not key:
        raise RuntimeError(
            "Missing PUBLIC_SUPABASE_URL or SUPABASE_SERVICE_ROLE_KEY "
            "(provide --env-file or set environment variables)."
        )
    return url.rstrip("/"), key


def api_request(
    url: str,
    service_key: str,
    method: str = "GET",
    payload: Optional[Dict[str, Any]] = None,
    extra_headers: Optional[Dict[str, str]] = None,
) -> Any:
    """Execute a JSON HTTP request against Supabase REST/Auth APIs."""
    parsed_url = urllib.parse.urlsplit(url)
    if parsed_url.scheme not in {"http", "https"} or not parsed_url.hostname:
        raise ValueError("Supabase URL must use HTTP or HTTPS and include a hostname.")
    if parsed_url.scheme == "http" and parsed_url.hostname not in {
        "localhost",
        "127.0.0.1",
        "::1",
    }:
        raise ValueError("Plain HTTP is only allowed for a local Supabase instance.")

    headers = {
        "apikey": service_key,
        "Authorization": f"Bearer {service_key}",
        "Content-Type": "application/json",
    }
    if extra_headers:
        headers.update(extra_headers)

    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    connection_type = (
        http.client.HTTPSConnection
        if parsed_url.scheme == "https"
        else http.client.HTTPConnection
    )
    connection = connection_type(parsed_url.hostname, parsed_url.port, timeout=30)
    request_path = urllib.parse.urlunsplit(
        ("", "", parsed_url.path or "/", parsed_url.query, "")
    )
    try:
        connection.request(method, request_path, body=data, headers=headers)
        response = connection.getresponse()
        body = response.read().decode("utf-8")
        if response.status >= 400:
            raise RuntimeError(f"HTTP {response.status} {method} {url}: {body}")
        return json.loads(body) if body else None
    finally:
        connection.close()


def find_profile_by_username(base_url: str, service_key: str, username: str) -> Dict[str, Any]:
    """Find exactly one profile matching username (case-insensitive)."""
    query = urllib.parse.urlencode({"select": "id,username,email,role"})
    rows: List[Dict[str, Any]] = api_request(f"{base_url}/rest/v1/profiles?{query}", service_key)
    target = username.strip().lower()
    matches = [row for row in rows if (row.get("username") or "").strip().lower() == target]

    if not matches:
        raise RuntimeError(f"No profile found with username '{username}'.")
    if len(matches) > 1:
        ids = ", ".join(str(m.get("id")) for m in matches)
        raise RuntimeError(f"Multiple profiles match username '{username}': {ids}")
    return matches[0]


def update_user_email(
    base_url: str,
    service_key: str,
    username: str,
    new_email: str,
    dry_run: bool = False,
) -> None:
    """Update a user's email in auth.users and public.profiles, then verify."""
    profile = find_profile_by_username(base_url, service_key, username)
    user_id = profile["id"]
    auth_user = api_request(f"{base_url}/auth/v1/admin/users/{user_id}", service_key)

    print(f"Matched user: id={user_id} username={profile.get('username')} role={profile.get('role')}")
    print(f"  auth.users.email      : {auth_user.get('email')} -> {new_email}")
    print(f"  public.profiles.email : {profile.get('email')} -> {new_email}")

    if dry_run:
        print("Dry run: no changes applied.")
        return

    updated_auth = api_request(
        f"{base_url}/auth/v1/admin/users/{user_id}",
        service_key,
        method="PUT",
        payload={"email": new_email, "email_confirm": True},
    )
    updated_profiles = api_request(
        f"{base_url}/rest/v1/profiles?id=eq.{urllib.parse.quote(user_id)}",
        service_key,
        method="PATCH",
        payload={"email": new_email},
        extra_headers={"Prefer": "return=representation"},
    )

    auth_email = (updated_auth or {}).get("email")
    prof_email = (updated_profiles or [{}])[0].get("email")
    if auth_email != new_email or prof_email != new_email:
        raise RuntimeError(
            f"Verification failed: auth.users.email={auth_email!r}, "
            f"public.profiles.email={prof_email!r}"
        )

    print("Verified: both auth.users and public.profiles updated.")


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Update a user's email in both Supabase auth.users and public.profiles."
    )
    parser.add_argument("username", help="Username in public.profiles (case-insensitive).")
    parser.add_argument("new_email", help="New email address to set in both tables.")
    parser.add_argument("--env-file", help="Path to .env file with Supabase credentials.")
    parser.add_argument("--dry-run", action="store_true", help="Preview changes without updating.")
    args = parser.parse_args()

    try:
        base_url, service_key = load_supabase_config(args.env_file)
        update_user_email(base_url, service_key, args.username, args.new_email, dry_run=args.dry_run)
    except Exception as exc:
        print(f"Error: {exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
