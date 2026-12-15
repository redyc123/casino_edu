set -eu
cd /opt/kafka/bin
broker="--bootstrap-server 127.0.0.1:9092"
until ./kafka-topics.sh $broker --list; do sleep 2; done
for pair in 'commands game bank' 'results bank game'; do
  set -- $pair
  topic=bank.operations.$1.v1
  ./kafka-topics.sh $broker --create --if-not-exists --topic "$topic" --partitions 1 --replication-factor 1
  ./kafka-acls.sh $broker --add --allow-principal User:$2 --operation Write --topic "$topic"
  ./kafka-acls.sh $broker --add --allow-principal User:$3 --consumer --topic "$topic" --group "$3"
done
./kafka-acls.sh $broker --add --allow-principal User:viewer --operation Describe --operation DescribeConfigs --cluster
./kafka-acls.sh $broker --add --allow-principal User:viewer --operation Read --operation DescribeConfigs --topic bank.operations.commands.v1 --topic bank.operations.results.v1
./kafka-acls.sh $broker --add --allow-principal User:viewer --operation Describe --group bank --group game
