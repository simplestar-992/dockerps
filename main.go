#!/usr/bin/env python3
"""
DockerPS - Docker container manager
List, inspect, and manage Docker containers
"""
import subprocess
import sys
import json

def list_containers(all=False):
    args = ["docker", "ps", "--format", "{{json .}}"]
    if all:
        args.append("-a")
    
    result = subprocess.run(args, capture_output=True, text=True)
    
    print(f"{'CONTAINER ID':<15} {'IMAGE':<30} {'COMMAND':<20} {'STATUS':<15} {'PORTS':<20}")
    print("=" * 100)
    
    for line in result.stdout.strip().split("\n"):
        if not line:
            continue
        try:
            c = json.loads(line)
            cid = c.get("ID", "")[:12]
            image = c.get("Image", "")[:28]
            cmd = c.get("Command", "")[:18]
            status = c.get("Status", "")[:13]
            ports = c.get("Ports", "")[:18]
            print(f"{cid:<15} {image:<30} {cmd:<20} {status:<15} {ports:<20}")
        except:
            pass

def stop_container(cid):
    subprocess.run(["docker", "stop", cid])
    print(f"Stopped: {cid}")

def start_container(cid):
    subprocess.run(["docker", "start", cid])
    print(f"Started: {cid}")

def remove_container(cid):
    subprocess.run(["docker", "rm", "-f", cid])
    print(f"Removed: {cid}")

def logs_container(cid, tail=50):
    subprocess.run(["docker", "logs", "--tail", str(tail), "-f", cid])

if __name__ == "__main__":
    if len(sys.argv) < 2:
        list_containers()
    elif sys.argv[1] == "-a":
        list_containers(all=True)
    elif sys.argv[1] == "stop":
        if len(sys.argv) > 2:
            stop_container(sys.argv[2])
    elif sys.argv[1] == "start":
        if len(sys.argv) > 2:
            start_container(sys.argv[2])
    elif sys.argv[1] == "rm":
        if len(sys.argv) > 2:
            remove_container(sys.argv[2])
    elif sys.argv[1] == "logs":
        if len(sys.argv) > 2:
            logs_container(sys.argv[2])
    else:
        print("Usage: dockerps [-a|stop|start|rm|logs] [container_id]")
