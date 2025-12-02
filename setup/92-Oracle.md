# 92-Oracle

## Note

This sets up the Oracle always free tier

## Motivation

I want to have a server that is always on and free to use with acceptable performance

## Steps

TODO: oracle guide

### Setup PAYG

### Setup Budget

### Setup VCN

### Setup Instances

You can create three instances with the following specs:

- 1 VM.Standard.A1.Flex with 4 cores, 24GB RAM and 100GB storage
- 2 VM.Standard.E2.1.Micro with each 50GB storage

There are other variations possible, but this is a good starting point

## Yabs Result

Both results are with 5GB swap

| Shape                  | OCPU | Threads | Memory | Disk  | Yabs                                                                      |
| ---------------------- | ---- | ------- | ------ | ----- | ------------------------------------------------------------------------- |
| VM.Standard.A1.Flex    | 4    | 4       | 24GB   | 100GB | <https://www.vpsbenchmarks.com/yabs/oracle_cloud-4c-23gb-20250326-72653d> |
| VM.Standard.E2.1.Micro | 1    | 2       | 1GB    | 50GB  | <https://www.vpsbenchmarks.com/yabs/oracle_cloud-2c-1gb-20250326-9e39b4>  |
