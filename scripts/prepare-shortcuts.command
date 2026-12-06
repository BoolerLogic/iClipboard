#!/bin/sh
# Sign the four English and four Spanish shortcut drafts on macOS.
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
if [ -d "$script_dir/unsigned/en" ]; then
    input_dir="$script_dir/unsigned"
    output_dir="$script_dir/signed"
else
    project_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
    input_dir="$project_root/shortcuts/unsigned"
    output_dir="$project_root/shortcuts/signed"
fi

pause_terminal() {
    printf '\nPress Return to close this window... '
    IFS= read -r response || true
}

if ! command -v shortcuts >/dev/null 2>&1; then
    printf 'Apple Shortcuts command-line tools are unavailable. Run this script on a Mac with Shortcuts installed.\n'
    pause_terminal
    exit 1
fi

for language in en es; do
    for shortcut in send receive save_pc save_iphone; do
        source="$input_dir/$language/$shortcut.shortcut"
        if [ ! -f "$source" ]; then
            printf 'Missing unsigned draft: %s/%s.shortcut\n' "$language" "$shortcut"
            pause_terminal
            exit 1
        fi
    done
done

mkdir -p "$output_dir/Logs"
stage_dir=$(mktemp -d "$output_dir/.staging.XXXXXX")
trap 'rm -rf "$stage_dir"' EXIT HUP INT TERM
failed=0
signed=0
total=8

for language in en es; do
    for shortcut in send receive save_pc save_iphone; do
        name="$shortcut.shortcut"
        source="$input_dir/$language/$name"
        staged="$stage_dir/$language/$name"
        mkdir -p "$output_dir/Logs/$language"
        log="$output_dir/Logs/$language/$name.log"
        mkdir -p "$stage_dir/$language"
        printf '\nSigning %s/%s\n' "$language" "$name"

        if command -v plutil >/dev/null 2>&1 && ! plutil -lint "$source" >"$log" 2>&1; then
            cat "$log"
            printf 'The input is not a valid property list. It was not sent to Apple.\n'
            failed=$((failed + 1))
            continue
        fi

        attempt=1
        complete=false
        while [ "$attempt" -le 3 ]; do
            rm -f "$staged"
            if shortcuts sign --mode anyone --input "$source" --output "$staged" >"$log" 2>&1; then
                if [ -s "$staged" ] && [ "$(dd if="$staged" bs=4 count=1 2>/dev/null)" = 'AEA1' ]; then
                    signed=$((signed + 1))
                    complete=true
                    break
                fi
                printf 'Apple did not return a valid signed shortcut container.\n' >>"$log"
            fi
            cat "$log"
            transient=false
            case "$(cat "$log")" in
                *'NSURLErrorDomain error 500'*|*'NSURLErrorDomain Code=500'*) transient=true ;;
            esac
            if [ "$transient" = false ] || [ "$attempt" -eq 3 ]; then
                break
            fi
            delay=$((attempt * 2))
            printf 'Apple returned error 500. Retrying in %s seconds (%s/3)...\n' "$delay" "$((attempt + 1))"
            sleep "$delay"
            attempt=$((attempt + 1))
        done
        if [ "$complete" = false ]; then
            rm -f "$staged"
            failed=$((failed + 1))
            printf 'Could not sign %s. The remaining drafts will still be processed.\nLog: %s\n' "$name" "$log"
        fi
    done
done

printf '\nApple Shortcuts signed: %s of %s.\n' "$signed" "$total"
if [ "$failed" -gt 0 ]; then
    printf 'Signing failed for %s files. Existing signed files were left unchanged.\n' "$failed"
    printf 'Review the logs in: %s/Logs\n' "$output_dir"
    open "$output_dir/Logs"
    pause_terminal
    exit 1
fi

for language in en es; do
    mkdir -p "$output_dir/$language"
    for shortcut in send receive save_pc save_iphone; do
        mv -f "$stage_dir/$language/$shortcut.shortcut" "$output_dir/$language/$shortcut.shortcut"
    done
done
printf 'The signed files are available in signed/en and signed/es.\n'
printf 'Test all eight shortcuts on an iPhone or iPad before including them in a release.\n'
open "$output_dir"
pause_terminal
