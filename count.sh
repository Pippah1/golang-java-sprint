total_count=$(find . -type f -o -type d | wc -l)
multiplied_count=$((total_count * 5))
printf "\t\vTotal files * 5: %d\v\n" "$multiplied_count"