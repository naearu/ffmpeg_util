
# 코덱 변환도구
안열리는 영상을 변환하기 위한 도구

## 빌드:
- **자동 생성**: `go generate && go build`
- **수동 빌드**: `go build -o h264.exe h264.go`

빌드된 파일과 같은 폴더에 FFMPEG 실행 파일이 필요함.
FFMPEG 실행파일 > https://ffmpeg.org/download.html#build-windows


## 사용방법
빌드된 h264.exe 파일에 영상을 드래그하여 놓으면
파일이름_h264.mp4 형식으로 영상 파일과 같은 경로에 파일을 생성함.