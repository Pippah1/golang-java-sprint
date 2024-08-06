times=$1


if [ "$times" -gt 100 ]; then
    times=100
fi
for ((i=1; i<=times; i++))
do
    echo "$i times I've printed rasmusmetsa"
done