count=$(find . -type f -o -type d | wc -l)
result=$((count * 5))
printf "\tTotal files * 5: %d\v\n" "$result"