package buffer

type BufferList struct {
	Buffers []*Buffer
}

func (bl *BufferList) AddBuffer(buffer *Buffer) *BufferList {
	bl.Buffers = append(bl.Buffers, buffer)
	return bl
}

func (bl *BufferList) RemoveBufferById(bufferId int) *BufferList {
	for i, buffer := range bl.Buffers {
		if buffer.BufferId == bufferId {
			bl.Buffers = append(bl.Buffers[:i], bl.Buffers[i+1:]...)
			break
		}
	}

	return bl
}

func (bl *BufferList) GetBufferById(bufferId int) *Buffer {
	for _, buffer := range bl.Buffers {
		if buffer.BufferId == bufferId {
			return buffer
		}
	}

	return nil
}

func (bl *BufferList) GetBufferByName(bufferName string) *Buffer {
	for _, buffer := range bl.Buffers {
		if buffer.BufferName == bufferName {
			return buffer
		}
	}

	return nil
}

func (bl *BufferList) RemoveBufferByName(bufferName string) *BufferList {
	for i, buffer := range bl.Buffers {
		if buffer.BufferName == bufferName {
			bl.Buffers = append(bl.Buffers[:i], bl.Buffers[i+1:]...)
			break
		}
	}

	return bl
}
