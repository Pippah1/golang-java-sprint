count=$(find . -type f -or -type d | wc -l)
result=$((count * 5))
printf " \vTotal files * 5: %d\v\n" "$result "