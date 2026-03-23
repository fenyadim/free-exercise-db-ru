#!/usr/bin/env python3
"""
Translate exercise JSON files from English to Russian using OpenRouter API.

Usage:
    python translate.py [--exercises-dir ./exercises] [--output-dir ./exercises_ru]
                        [--skip-existing] [--limit N] [--model MODEL]

Requires:
    OPENROUTER_API_KEY environment variable
"""

import argparse
import json
import os
import sys
import time
from pathlib import Path

from openai import OpenAI
from tqdm import tqdm


SYSTEM_PROMPT = """You are a professional fitness and sports terminology translator.
Translate the given exercise data from English to Russian.
Return ONLY a valid JSON object with two fields:
- "name_ru": Russian translation of the exercise name
- "instructions_ru": array of Russian translations of each instruction string

Rules:
- Use correct Russian fitness/gym terminology
- Keep numbered steps if present
- Translate naturally, not word-for-word
- Do not add extra fields
"""


def build_user_prompt(name: str, instructions: list[str]) -> str:
    data = {"name": name, "instructions": instructions}
    return f"Translate this exercise:\n{json.dumps(data, ensure_ascii=False, indent=2)}"


def translate_exercise(client: OpenAI, model: str, name: str, instructions: list[str], retries: int = 3) -> dict:
    """Call OpenRouter API and return {name_ru, instructions_ru}. Retries with backoff."""
    for attempt in range(retries):
        try:
            response = client.chat.completions.create(
                model=model,
                messages=[
                    {"role": "system", "content": SYSTEM_PROMPT},
                    {"role": "user", "content": build_user_prompt(name, instructions)},
                ],
                response_format={"type": "json_object"},
                temperature=0.3,
            )
            content = response.choices[0].message.content
            result = json.loads(content)

            # Validate expected fields
            if "name_ru" not in result or "instructions_ru" not in result:
                raise ValueError(f"Missing fields in response: {list(result.keys())}")
            if not isinstance(result["instructions_ru"], list):
                raise ValueError("instructions_ru must be a list")

            return result

        except Exception as exc:
            if attempt < retries - 1:
                wait = 2 ** attempt  # 1s, 2s, 4s
                print(f"\n  [retry {attempt + 1}/{retries - 1}] Error: {exc}. Waiting {wait}s...", file=sys.stderr)
                time.sleep(wait)
            else:
                raise


def main():
    parser = argparse.ArgumentParser(description="Translate exercise JSONs to Russian")
    parser.add_argument("--exercises-dir", default="./exercises", help="Source directory with original JSONs")
    parser.add_argument("--output-dir", default="./exercises_ru", help="Output directory for translated JSONs")
    parser.add_argument("--skip-existing", action="store_true", help="Skip files that already exist in output dir")
    parser.add_argument("--limit", type=int, default=None, help="Process only first N files (for testing)")
    parser.add_argument(
        "--model",
        default="google/gemini-2.0-flash-001",
        help="OpenRouter model ID (default: google/gemini-2.0-flash-001)",
    )
    args = parser.parse_args()

    api_key = os.environ.get("OPENROUTER_API_KEY")
    if not api_key:
        print("Error: OPENROUTER_API_KEY environment variable is not set.", file=sys.stderr)
        sys.exit(1)

    exercises_dir = Path(args.exercises_dir)
    output_dir = Path(args.output_dir)

    if not exercises_dir.exists():
        print(f"Error: exercises directory not found: {exercises_dir}", file=sys.stderr)
        sys.exit(1)

    output_dir.mkdir(parents=True, exist_ok=True)

    json_files = sorted(exercises_dir.glob("*.json"))
    if not json_files:
        print(f"No .json files found in {exercises_dir}", file=sys.stderr)
        sys.exit(1)

    if args.limit:
        json_files = json_files[: args.limit]

    client = OpenAI(
        api_key=api_key,
        base_url="https://openrouter.ai/api/v1",
    )
    model = args.model

    skipped = 0
    errors = 0

    with tqdm(json_files, unit="file", desc="Translating") as pbar:
        for src_path in pbar:
            out_path = output_dir / src_path.name
            pbar.set_postfix(file=src_path.stem[:30])

            if args.skip_existing and out_path.exists():
                skipped += 1
                continue

            try:
                with open(src_path, encoding="utf-8") as f:
                    exercise = json.load(f)
            except json.JSONDecodeError as exc:
                tqdm.write(f"  [skip] Invalid JSON in {src_path.name}: {exc}")
                errors += 1
                continue

            name = exercise.get("name", "")
            instructions = exercise.get("instructions", [])

            if not name:
                tqdm.write(f"  [skip] No 'name' field in {src_path.name}")
                errors += 1
                continue

            try:
                translation = translate_exercise(client, model, name, instructions)
            except Exception as exc:
                tqdm.write(f"  [error] Failed to translate {src_path.name}: {exc}")
                errors += 1
                continue

            # Merge: keep all original fields, add ru fields
            translated = dict(exercise)
            translated["name_ru"] = translation["name_ru"]
            translated["instructions_ru"] = translation["instructions_ru"]

            with open(out_path, "w", encoding="utf-8") as f:
                json.dump(translated, f, ensure_ascii=False, indent=2)

            # Polite delay to avoid rate limiting
            time.sleep(0.1)

    print(f"\nDone. Processed: {len(json_files) - skipped - errors}, Skipped: {skipped}, Errors: {errors}")


if __name__ == "__main__":
    main()
